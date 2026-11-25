package httpapi

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"reflect"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// bodyKey keys the body guarded read, in the request's context.
type bodyKey struct{}

func withBody(ctx context.Context, body []byte) context.Context {
	return context.WithValue(ctx, bodyKey{}, body)
}

// exactBody is the strict middleware that holds a request body to its
// schema's property names, as the contract says (section 1: unknown
// properties are refused). The generated binding uses encoding/json, which
// ignores a property it does not know and matches names in any case; this
// decodes the body guarded kept once more, into a new value of the
// operation's body type, with names matched exactly and an unknown one, or
// one given twice, refused as errs.ErrInvalid. An operation without a body
// passes untouched.
func exactBody(next func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error), _ string) func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		field := reflect.ValueOf(request)
		if field.Kind() == reflect.Struct {
			field = field.FieldByName("Body")
		}
		body, kept := ctx.Value(bodyKey{}).([]byte)
		if field.IsValid() && field.Kind() == reflect.Pointer && kept {
			fresh := reflect.New(field.Type().Elem()).Interface()
			if err := json.Unmarshal(body, fresh, json.RejectUnknownMembers(true)); err != nil {
				return nil, fmt.Errorf("the body does not match the operation's schema: %w", errs.ErrInvalid)
			}
		}
		return next(ctx, w, r, request)
	}
}
