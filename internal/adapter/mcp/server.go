// Package mcp serves the console's read models to agents over loopback HTTP.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/gitops"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
	"github.com/egeominotti/ometsuke/internal/domain/kernelmap"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Uses includes only the application methods advertised by these tools.
type Uses struct {
	Viewer         app.LedgerReader
	Policies       app.PolicyReader
	Desk           app.CaseReader
	Health         app.HealthReader
	Audit          app.AuditReader
	Proposals      app.Proposals
	KernelLive     func() kernelmap.Snapshot
	LiveSockets    func() ([]firewallmap.SocketInfo, bool)
	MemoryScan     func() ([]memmap.RawProcess, bool)
	MemoryProc     func(uint32) (memmap.RawProcess, bool)
	ForensicsSweep func([]uint32) forensics.RawHostSweep
	Posture        func() hardening.Report
	AuditVerify    func(context.Context) (audit.ChainReport, error)
	LatestSweep    func(context.Context) (*forensics.HostSweepReport, error)
	FIM            func(map[string]string) forensics.FIMReport
	FleetNodes     func(context.Context, domainfleet.NodeQuery) (domainfleet.NodePage, error)
	FleetRPC       func(context.Context, domainfleet.NodeID, string, json.RawMessage) (domainfleet.RPCReply, error)
	FourEyesList   func(context.Context, string, int) ([]seal.Approval, error)
	GitOpsSpecs    func(packID string) []gitops.PolicySpec
}

func Handler(u Uses, version string, log *slog.Logger) http.Handler {
	if log == nil {
		log = slog.Default()
	}
	s := newServer(u, version, log)
	return sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return s }, &sdk.StreamableHTTPOptions{
		Stateless: true, JSONResponse: true, PropagateRequestCancellation: true,
		MaxRequestBodyBytes: 1 << 20, Logger: log,
	})
}

type tools struct {
	Uses
	server *sdk.Server
	log    *slog.Logger
}

func newServer(u Uses, version string, log *slog.Logger) *sdk.Server {
	t := tools{u, sdk.NewServer(&sdk.Implementation{Name: "ometsuke", Version: version}, nil), log}
	t.ledgerTools()
	t.policyTools()
	t.caseTools()
	t.proposalTools()
	t.systemTools()
	t.forensicsTools()
	t.enterpriseTools()
	t.fleetTools()
	t.governanceTools()
	return t.server
}

func schema[T any]() *jsonschema.Schema {
	s, err := jsonschema.For[T](nil)
	if err != nil {
		panic(err)
	} // a programmer error in a tool declaration
	return s
}

func register[T any](t tools, name, description string, s *jsonschema.Schema, read func(context.Context, T) (any, error)) {
	ann := &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(false)}
	registerTool(t, name, description, s, ann, func(ctx context.Context, _ string, input T) (any, error) {
		return read(ctx, input)
	})
}

func registerProposal[T any](t tools, name, description string, s *jsonschema.Schema, propose func(context.Context, string, T) (any, error)) {
	ann := &sdk.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: new(false), IdempotentHint: false, OpenWorldHint: new(false)}
	registerTool(t, name, description, s, ann, propose)
}

func registerTool[T any](t tools, name, description string, s *jsonschema.Schema, ann *sdk.ToolAnnotations, run func(context.Context, string, T) (any, error)) {
	t.server.AddTool(&sdk.Tool{Name: name, Description: description, InputSchema: s, Annotations: ann}, func(ctx context.Context, r *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		start := time.Now()
		agent := clientName(r.Session.InitializeParams())
		defer func() {
			t.log.InfoContext(ctx, "MCP tool call", "tool", name, "client", agent, "duration", time.Since(start))
		}()
		var input T
		raw := bytes.TrimSpace(r.Params.Arguments)
		if len(raw) > 0 && !bytes.Equal(raw, []byte("null")) {
			if raw[0] != '{' {
				return problem(t.log, errs.Invalid("Invalid request", "The arguments must be one JSON object.")), nil
			}
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&input); err != nil {
				detail := "The tool arguments contain an unknown field or a value of the wrong type."
				if e, ok := errors.AsType[*json.UnmarshalTypeError](err); ok && e.Field != "" {
					detail = e.Field + " has the wrong type."
				}
				return problem(t.log, errs.Invalid("Invalid request", detail)), nil
			}
		}
		v, err := run(ctx, agent, input)
		if err == nil {
			var out *sdk.CallToolResult
			out, err = result(v)
			if err == nil {
				return out, nil
			}
		}
		return problem(t.log, err), nil
	})
}

func clientName(p *sdk.InitializeParams) string {
	if p == nil || p.ClientInfo == nil {
		return "unnamed client"
	}
	name := p.ClientInfo.Name
	// Keep the log a single bounded field even when a client supplies arbitrary data.
	if name == "" || len(name) > 80 || strings.ContainsFunc(name, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(" ._-", r)
	}) {
		return "unnamed client"
	}
	clean, _ := disclosure.Redact(name)
	return clean
}
func missing() error {
	return errs.NotConfigured("Not configured", "This read service is unavailable.")
}
