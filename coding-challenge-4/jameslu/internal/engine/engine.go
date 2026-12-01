// Package engine turns an order into a quote. It is one sequential pass:
// rule set → input checks → addresses → route → price (this file and
// price.go), then dispatch and the first-output-per-order_id store (Phase 4).
package engine

import (
	"fmt"

	"mergerday/internal/dataset"
	"mergerday/internal/date"
	"mergerday/internal/route"
)

// Reasons for a rejected order (README 2.7), in the order of the checks.
const (
	NO_PRICE_BOARD      = "NO_PRICE_BOARD"
	UNKNOWN_PROVINCE    = "UNKNOWN_PROVINCE"
	MISSING_DISTRICT    = "MISSING_DISTRICT"
	BAD_WEIGHT          = "BAD_WEIGHT"
	BAD_DIMENSIONS      = "BAD_DIMENSIONS"
	UNKNOWN_WARD        = "UNKNOWN_WARD"
	UNKNOWN_NEW_ADDRESS = "UNKNOWN_NEW_ADDRESS"
	NO_ROUTE            = "NO_ROUTE"
	TOO_HEAVY           = "TOO_HEAVY"
)

// The vehicles the distance rule chooses between (README 2.5.4). Their fuel,
// fees and capacity come from the data.
const (
	Motorbike = "motorbike"
	Truck     = "truck"
)

// Engine holds the data of one run and, from Phase 4, its state.
type Engine struct {
	data  *dataset.Data
	roads *route.Graph
}

// New builds an engine over a loaded data folder.
func New(data *dataset.Data) (*Engine, error) {
	for _, v := range []string{Motorbike, Truck} {
		if _, ok := data.Fees.Fuel[v]; !ok {
			return nil, fmt.Errorf("fees.json: the distance rule needs a fuel setting for %s", v)
		}
	}
	return &Engine{data: data, roads: route.New(data.Roads.Roads)}, nil
}

// Rules is the rule set of one order date. The merger and the distance rule
// are independent flags, each read from its own data file, so they work in
// either order (I-14, T-02).
type Rules struct {
	Date       date.Date
	Merged     bool // on or after the effective_from of mapping.csv
	DistanceOn bool // on or after the effective_from of roads.json
	Fuel       dataset.FuelPrices
}

// RulesFor returns the rule set of an order date; ok is false before the
// first fuel board (NO_PRICE_BOARD).
func (e *Engine) RulesFor(day date.Date) (Rules, bool) {
	fuel, ok := e.data.Fuel.LatestOnOrBefore(day)
	if !ok {
		return Rules{}, false
	}
	return Rules{
		Date:       day,
		Merged:     day >= e.data.Mapping.Date,
		DistanceOn: day >= e.data.Roads.Date,
		Fuel:       fuel,
	}, true
}
