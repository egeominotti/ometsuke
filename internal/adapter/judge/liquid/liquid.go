// Package liquid is the judge of Liquid AI's decision models, such as
// d1-ultra, on the System One wire (docs/research/decision-models.md).
package liquid

import (
	"github.com/egeominotti/ometsuke/internal/adapter/shared/systemone"
	"github.com/egeominotti/ometsuke/internal/app/port"
)

// Name is the judge's name in a graph's pin.
const Name = "liquid"

// path is the endpoint below the base URL, https://api.liquid.ai by
// default.
const path = "/decisions/v1/systemone"

// New is the Liquid judge at baseURL, with the key key returns, which comes
// from the variable keyName (LIQUID_API_KEY). baseURL must be https, or
// http on a loopback host. The model is the graph's pin, sent as it is:
// Liquid now calls d1-ultra deprecated in favour of d1.2-ultra, and the
// maintainer chooses which to pin. Offers answers true: Liquid documents
// no list of models.
func New(baseURL, keyName string, key func() string) (port.Judge, error) {
	j, err := systemone.NewJudge(Name, baseURL, path, keyName, key)
	if err != nil {
		return nil, err
	}
	return j, nil
}
