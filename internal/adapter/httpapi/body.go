package httpapi

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http"
	"reflect"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// bodyKey keys the body guarded read, in the request's context.
type bodyKey struct{}

func withBody(ctx context.Context, body []byte) context.Context {
	return context.WithValue(ctx, bodyKey{}, body)
}

// exactBody is the strict middleware that holds a request body to its
// schema, as the contract says (section 1): the body is one JSON object,
// never null; it names only the schema's properties, each once and in its
// exact spelling; and it names every property the schema requires. The
// generated binding uses encoding/json, which takes null, ignores a
// property it does not know and matches names in any case, so this decodes
// the body guarded kept once more, into a new value of the operation's body
// type, with encoding/json/v2. A refusal is an errs.Invalid in words. An
// operation without a body passes untouched.
func exactBody(next func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error), _ string) func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		field := reflect.ValueOf(request)
		if field.Kind() == reflect.Struct {
			field = field.FieldByName("Body")
		}
		body, kept := ctx.Value(bodyKey{}).([]byte)
		if field.IsValid() && field.Kind() == reflect.Pointer && kept {
			if err := checkBody(body, field.Type().Elem()); err != nil {
				return nil, err
			}
		}
		return next(ctx, w, r, request)
	}
}

// checkBody refuses body unless it is one object of type t's schema.
func checkBody(body []byte, t reflect.Type) error {
	var members map[string]jsontext.Value
	if err := json.Unmarshal(body, &members); err != nil || members == nil {
		return errs.Invalid(invalidTitle, "The body must be one JSON object.")
	}
	if err := json.Unmarshal(body, reflect.New(t).Interface(), json.RejectUnknownMembers(true)); err != nil {
		return errs.Invalid(invalidTitle, wrongProperty)
	}
	return checkMembers(members, t)
}

// checkMembers validates required fields and schema fields explicitly tagged
// nonnull. JSON null otherwise decodes into a Go scalar's zero value.
func checkMembers(members map[string]jsontext.Value, t reflect.Type) error {
	if t.Kind() != reflect.Struct {
		return nil
	}
	for f := range t.Fields() {
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		value, present := members[name]
		if !present && !strings.Contains(opts, "omitempty") {
			return errs.Invalid(invalidTitle, name+" is required.")
		}
		if present && f.Tag.Get("nonnull") == "true" && value.Kind() == 'n' {
			return errs.Invalid(invalidTitle, name+" cannot be null.")
		}
	}
	return nil
}

const (
	// invalidTitle heads a refused request (contract section 1).
	invalidTitle = "Invalid request"
	// wrongProperty says why a body that is an object does not fit.
	wrongProperty = "The body names a property the operation does not take, names one twice, or gives one a value of the wrong type."
)
