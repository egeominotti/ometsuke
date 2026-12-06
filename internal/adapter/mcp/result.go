package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const Preface = protocol.Preface

func result(wire any) (*sdk.CallToolResult, error) {
	raw, err := json.Marshal(wire)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	v = screenValue(v, false, make(map[string]bool))
	raw, err = json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: Preface + "\n\n" + string(raw)}}, StructuredContent: v}, nil
}

func problem(log *slog.Logger, err error) *sdk.CallToolResult {
	status, p := apitypes.ProblemFor(err)
	if status >= http.StatusInternalServerError && !errors.Is(err, errs.ErrNotConfigured) {
		log.Error("MCP read failed", "status", status)
		p.Title = "Ometsuke could not answer"
		p.Detail = nil
	}
	// Only the public contract's title and detail reach the agent. Encoding the
	// problem as data also keeps any attacker-supplied detail inside a JSON string.
	data := map[string]string{"title": p.Title}
	if p.Detail != nil {
		data["detail"] = *p.Detail
	}
	r, _ := result(data)
	r.IsError = true
	return r
}

func screenValue(v any, sensitive bool, fieldNames map[string]bool) any {
	switch x := v.(type) {
	case string:
		if sensitive {
			return disclosure.Redacted
		}
		clean, _ := disclosure.Redact(x)
		return escapeInvisible(clean)
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, value := range x {
			s, seen := fieldNames[k]
			if !seen {
				// Ask the disclosure rule about a synthetic field value, so that
				// structured secrets keep their original array/object shape.
				quoted, _ := json.Marshal(k)
				_, n := disclosure.Redact(string(quoted) + `:"field-value"`)
				s = n != 0
				fieldNames[k] = s
			}
			key, _ := disclosure.Redact(k)
			if sensitive {
				// Keys in an untyped credential object can hold credential text.
				key = disclosure.Redacted + strconv.Itoa(len(out)+1)
			}
			out[key] = screenValue(value, sensitive || s, fieldNames)
		}
		return out
	case []any:
		return screenList(x, sensitive, fieldNames)
	default:
		return v
	}
}

func screenList(list []any, sensitive bool, fieldNames map[string]bool) []any {
	// A flag and its credential can occupy separate argv elements. Check each
	// contiguous string run together; preserve its slots if screening crosses
	// an element boundary and the original offsets are no longer meaningful.
	for i := 0; i < len(list); {
		if _, ok := list[i].(string); !ok {
			list[i] = screenValue(list[i], sensitive, fieldNames)
			i++
			continue
		}
		start := i
		var raw, clean []string
		for i < len(list) {
			s, ok := list[i].(string)
			if !ok {
				break
			}
			raw = append(raw, s)
			v := screenValue(s, sensitive, fieldNames).(string)
			clean = append(clean, v)
			list[i] = v
			i++
		}
		if len(raw) > 1 && !sensitive {
			redacted, _ := disclosure.Redact(strings.Join(raw, " "))
			if redacted != strings.Join(clean, " ") {
				for pos := start; pos < i; pos++ {
					list[pos] = disclosure.Redacted
				}
			}
		}
	}
	return list
}

// escapeInvisible replaces Unicode format/bidi/tag-block control runes with \uXXXX
// escapes so hidden prompt-injection payloads cannot reach MCP LLM clients verbatim.
func escapeInvisible(s string) string {
	if !strings.ContainsFunc(s, disclosure.Invisible) {
		return s
	}
	var out strings.Builder
	out.Grow(len(s) + 16)
	for _, r := range s {
		if !disclosure.Invisible(r) {
			out.WriteRune(r)
			continue
		}
		if r > 0xffff {
			hi, lo := utf16.EncodeRune(r)
			out.WriteString(`\u` + strconv.FormatUint(uint64(hi)|0x10000, 16)[1:])
			out.WriteString(`\u` + strconv.FormatUint(uint64(lo)|0x10000, 16)[1:])
			continue
		}
		out.WriteString(`\u` + strconv.FormatUint(uint64(r)|0x10000, 16)[1:])
	}
	return out.String()
}
