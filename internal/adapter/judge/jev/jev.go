// Package jev is the judge of TypeSafe's jev models, on the System One
// wire (docs/research/decision-models.md).
package jev

import (
	"github.com/egeominotti/ometsuke/internal/adapter/shared/systemone"
	"github.com/egeominotti/ometsuke/internal/app/port"
)

// Name is the judge's name in a graph's pin.
const Name = "jev"

// path is the endpoint below the base URL, https://api.typesafe.ai by
// default.
const path = "/v1/systemone"

// New is the jev judge at baseURL, with the key key returns, which comes
// from the variable keyName (TYPESAFE_API_KEY). baseURL must be https, or
// http on a loopback host. Offers answers true: GET /v1/models exists, but
// the shape of its answer is not documented.
func New(baseURL, keyName string, key func() string) (port.Judge, error) {
	j, err := systemone.NewJudge(Name, baseURL, path, keyName, key)
	if err != nil {
		return nil, err
	}
	return j, nil
}
