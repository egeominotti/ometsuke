package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/google/jsonschema-go/jsonschema"
)

type noArgs struct{}
type entryArgs struct {
	ID string `json:"id"`
}
type treeArgs struct {
	Container string `json:"container"`
}

func bounded(s *jsonschema.Schema, min, max, def int) {
	s.Minimum = new(float64(min))
	s.Maximum = new(float64(max))
	s.Default = json.RawMessage(fmt.Sprint(def))
}

func (t tools) ledgerTools() {
	query := schema[apitypes.ListEntriesParams]()
	// MCP intentionally caps agent reads at 100. HTTP supports larger pages.
	bounded(query.Properties["limit"], 1, 100, 20)
	register(t, protocol.Query, "Read a page of recorded ledger entries.", query, func(ctx context.Context, args apitypes.ListEntriesParams) (any, error) {
		if args.Limit == nil {
			args.Limit = new(20)
		}
		if *args.Limit < 1 || *args.Limit > 100 {
			return nil, errs.Invalid("Invalid request", "limit must be between 1 and 100.")
		}
		q, err := apitypes.ToQuery(args)
		if err != nil {
			return nil, err
		}
		if t.Viewer == nil {
			return nil, missing()
		}
		v, err := t.Viewer.Entries(ctx, q)
		return apitypes.FromPage(v), err
	})
	register(t, protocol.Entry, "Read an entry and its recorded process, container and lineage.", schema[entryArgs](), func(ctx context.Context, args entryArgs) (any, error) {
		if args.ID == "" {
			return nil, errs.Invalid("Invalid request", "id is required.")
		}
		if t.Viewer == nil {
			return nil, missing()
		}
		v, err := t.Viewer.Entry(ctx, ledger.EntryID(args.ID))
		return apitypes.FromDetail(v), err
	})
	register(t, protocol.Tree, "Read a container's recorded process tree.", schema[treeArgs](), func(ctx context.Context, args treeArgs) (any, error) {
		if args.Container == "" {
			return nil, errs.Invalid("Invalid request", "container is required.")
		}
		if t.Viewer == nil {
			return nil, missing()
		}
		v, err := t.Viewer.Tree(ctx, ledger.ContainerID(args.Container))
		return apitypes.FromTree(v), err
	})
}
