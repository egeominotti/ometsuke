package httpapi

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"io"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// jsonPayloads are the documents the API encodes most: one entry, as the
// stream sends it, and a page of 100 entries, as listEntries answers.
func jsonPayloads(tb testing.TB) map[string]any {
	es := labEntries(tb)
	var page ledger.Page
	for len(page.Entries) < ledger.DefaultLimit {
		page.Entries = append(page.Entries, es...)
	}
	page.Entries = page.Entries[:ledger.DefaultLimit]
	return map[string]any{
		"entry": apitypes.FromEntry(es[46]), // the kprobe from the container
		"page":  apitypes.FromPage(page),
	}
}

// BenchmarkJSON compares the encoders the API could use on its own
// payloads: encoding/json's v1 API (backed by v2 since Go 1.27), and
// encoding/json/v2 with the options that keep v1's output.
func BenchmarkJSON(b *testing.B) {
	for name, v := range jsonPayloads(b) {
		b.Run(name+"/v1-Marshal", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := jsonv1.Marshal(v); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(name+"/v1-Encoder", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := jsonv1.NewEncoder(io.Discard).Encode(v); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(name+"/v2-Marshal", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := json.Marshal(v, wireJSON); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(name+"/v2-MarshalWrite", func(b *testing.B) {
			b.ReportAllocs()
			var buf bytes.Buffer
			for b.Loop() {
				buf.Reset()
				if err := json.MarshalWrite(&buf, v, wireJSON); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
