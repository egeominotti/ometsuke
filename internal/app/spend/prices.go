package spend

import (
	"log/slog"
	"maps"
	"sync"

	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
)

// Prices are what each judge, by name, and each model, by its exact model
// name, charge.
type Prices struct{ Judges, Models map[string]budget.Price }

// DefaultPrices are the published prices (external-apis sections 3 to 5):
// jev and Liquid charge $0.042 per million input tokens and nothing for
// output; claude-opus-5-5 $4 and $20, claude-sonnet-5-5 $2 and $10.
func DefaultPrices() Prices {
	return Prices{
		Judges: map[string]budget.Price{
			"jev":    {InputPerMTok: 42_000},
			"liquid": {InputPerMTok: 42_000},
		},
		Models: map[string]budget.Price{
			"claude-opus-5-5":   {InputPerMTok: 4_000_000, OutputPerMTok: 20_000_000},
			"claude-sonnet-5-5": {InputPerMTok: 2_000_000, OutputPerMTok: 10_000_000},
		},
	}
}

// Judge is the price of the judge named name.
func (p Prices) Judge(name string) budget.Price { return p.lookup("judge", name, name, p.Judges) }

// Model is the price of the model named name.
func (p Prices) Model(name string) budget.Price { return p.ModelForUsage(name, name) }

// ModelForUsage looks up the real price while keeping unsafe identifiers out of logs.
func (p Prices) ModelForUsage(name, label string) budget.Price {
	return p.lookup("model", name, disclosure.ModelLabel(label), p.Models)
}

// warned holds the "kind/name" of each unknown price already logged, so
// each is logged once per process.
var warned sync.Map

// lookup returns table's price of name. A name the table does not hold is
// priced as the dearest entry, the highest input and the highest output
// price in the table (in both tables when it is empty). The estimate can
// differ from the provider invoice. The fallback is logged once per name.
func (p Prices) lookup(kind, name, label string, table map[string]budget.Price) budget.Price {
	if price, ok := table[name]; ok {
		return price
	}
	pool := table
	if len(pool) == 0 {
		pool = maps.Clone(p.Judges)
		if pool == nil {
			pool = map[string]budget.Price{}
		}
		maps.Copy(pool, p.Models)
	}
	var dearest budget.Price
	for price := range maps.Values(pool) {
		dearest.InputPerMTok = max(dearest.InputPerMTok, price.InputPerMTok)
		dearest.OutputPerMTok = max(dearest.OutputPerMTok, price.OutputPerMTok)
	}
	if _, seen := warned.LoadOrStore(kind+"/"+label, true); !seen {
		slog.Default().Warn("no price is known for this "+kind+"; estimating usage at the highest configured input and output rates",
			kind, label, "input_micros_per_mtok", int64(dearest.InputPerMTok), "output_micros_per_mtok", int64(dearest.OutputPerMTok))
	}
	return dearest
}
