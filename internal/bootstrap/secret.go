package bootstrap

import (
	"encoding/json"
	"fmt"
	"log/slog"
)

// Secret is a credential and where it came from. Its value is reachable only
// through Reveal: printing it with any fmt verb, logging it with slog or
// encoding it as JSON gives "[set]" or "[not set]", so a Config can be
// printed, logged or encoded whole without showing a key. The value sits
// behind a *string so that where fmt cannot call these methods (a Secret in
// an unexported field), it prints an address, never the value: fmt
// dereferences a pointer to a struct, a slice or a map, but not to a string.
type Secret struct {
	value  *string
	source string
}

// newSecret is a Secret with value read from source, such as "the
// environment (TYPESAFE_API_KEY)". An empty value is a secret that is not set.
func newSecret(value, source string) Secret {
	if value == "" {
		return Secret{}
	}
	return Secret{value: &value, source: source}
}

// Set reports whether the secret has a value.
func (s Secret) Set() bool { return s.value != nil }

// Reveal returns the value. Only the adapter that sends the credential to its
// own service calls it.
func (s Secret) Reveal() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

// Source names where the value came from, such as "the environment
// (TYPESAFE_API_KEY)" or "the config file /etc/ometsuke/ometsuke.env"; it is
// empty when the secret is not set.
func (s Secret) Source() string { return s.source }

// String is "[set]" or "[not set]".
func (s Secret) String() string {
	if s.Set() {
		return "[set]"
	}
	return "[not set]"
}

// GoString is the same as String, for %#v.
func (s Secret) GoString() string { return s.String() }

// Format writes String for every verb, so no verb (%x, %d, %+v …) reaches the
// fields.
func (s Secret) Format(f fmt.State, _ rune) { fmt.Fprint(f, s.String()) }

// LogValue is String, for slog.
func (s Secret) LogValue() slog.Value { return slog.StringValue(s.String()) }

// MarshalJSON encodes String.
func (s Secret) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

// MarshalText encodes String, for encoders that use encoding.TextMarshaler.
func (s Secret) MarshalText() ([]byte, error) { return []byte(s.String()), nil }
