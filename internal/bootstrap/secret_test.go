package bootstrap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// fakeKey is a made-up credential; no test uses a real one.
const fakeKey = "fake-key-0123456789"

func TestSecretNeverShowsItsValue(t *testing.T) {
	s := newSecret(fakeKey, "the environment (TYPESAFE_API_KEY)")
	cfg := Config{TypesafeKey: s}
	outputs := map[string]string{
		"fmt.Sprint secret": fmt.Sprint(s),
		"fmt.Sprint config": fmt.Sprint(cfg),
	}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d"} {
		outputs["secret "+verb] = fmt.Sprintf(verb, s)
		outputs["config "+verb] = fmt.Sprintf(verb, cfg)
	}
	for name, h := range map[string]func(*bytes.Buffer) slog.Handler{
		"slog text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"slog json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	} {
		var buf bytes.Buffer
		slog.New(h(&buf)).Info("started", "key", s, "config", cfg)
		outputs[name] = buf.String()
	}
	for name, v := range map[string]any{"json secret": s, "json config": cfg} {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		outputs[name] = string(data)
	}
	hexValue := hex.EncodeToString([]byte(fakeKey))
	for name, out := range outputs {
		if strings.Contains(out, fakeKey) || strings.Contains(strings.ToLower(out), hexValue) {
			t.Errorf("%s shows the value: %s", name, out)
		}
		if !strings.Contains(out, "[set]") {
			t.Errorf("%s does not say [set]: %s", name, out)
		}
	}
}

// holder keeps a Secret in an unexported field, where fmt cannot call its
// methods and prints the fields it can reach instead.
type holder struct {
	name string
	key  Secret
	keys []Secret
}

func TestASecretInAnUnexportedFieldStaysHidden(t *testing.T) {
	s := newSecret(fakeKey, "the environment (LIQUID_API_KEY)")
	h := holder{name: "liquid", key: s, keys: []Secret{s}}
	hexValue := hex.EncodeToString([]byte(fakeKey))
	for _, v := range []any{h, &h, []holder{h}, map[string]holder{"h": h}} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
			out := fmt.Sprintf(verb, v)
			if strings.Contains(out, fakeKey) || strings.Contains(strings.ToLower(out), hexValue) {
				t.Errorf("%s of %T shows the value: %s", verb, v, out)
			}
		}
	}
	var buf bytes.Buffer
	slog.New(slog.NewTextHandler(&buf, nil)).Info("x", "holder", h)
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("x", "holder", h)
	if strings.Contains(buf.String(), fakeKey) {
		t.Errorf("slog shows the value: %s", buf.String())
	}
}

func TestSecretRevealsItsValueAndSource(t *testing.T) {
	s := newSecret(fakeKey, "the config file /etc/ometsuke/ometsuke.env")
	if !s.Set() || s.Reveal() != fakeKey {
		t.Errorf("Set = %v, Reveal = %q; want true and the value", s.Set(), s.Reveal())
	}
	if got := s.Source(); got != "the config file /etc/ometsuke/ometsuke.env" {
		t.Errorf("Source = %q", got)
	}
	if got := s.LogValue().String(); got != "[set]" {
		t.Errorf("LogValue = %q, want [set]", got)
	}
}

func TestAnUnsetSecretSaysSo(t *testing.T) {
	var s Secret
	if s.Set() || s.Reveal() != "" || s.Source() != "" {
		t.Errorf("zero Secret: Set %v, Reveal %q, Source %q", s.Set(), s.Reveal(), s.Source())
	}
	if got := fmt.Sprintf("%v %s %#v", s, s, s); got != "[not set] [not set] [not set]" {
		t.Errorf("formatted = %q", got)
	}
	if data, err := json.Marshal(s); err != nil || string(data) != `"[not set]"` {
		t.Errorf("json = %s, %v", data, err)
	}
	if got := s.LogValue().String(); got != "[not set]" {
		t.Errorf("LogValue = %q", got)
	}
	if got := newSecret("", "the environment (X)"); got.Set() || got.Source() != "" {
		t.Errorf("an empty value made a set secret: %v from %q", got.Set(), got.Source())
	}
}
