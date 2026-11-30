// Package order reads one input line (README 2.7). It records what the input
// checks need and decides nothing: the engine runs the checks in order.
package order

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"mergerday/internal/date"
	"mergerday/internal/names"
	"mergerday/internal/num"
)

// Address holds normalised names. District and ward are missing when absent,
// null or empty after trimming (I-01).
type Address struct {
	Province, District, Ward string
	HasDistrict, HasWard     bool
}

// Order is one parsed input line.
type Order struct {
	ID   string
	Date date.Date
	From Address
	To   Address

	WeightG  int64
	WeightOK bool // a positive whole number (BAD_WEIGHT otherwise)

	HasDims                     bool // at least one dimension present and not null (I-03)
	DimsOK                      bool // no dimensions, or all three positive whole numbers
	LengthCM, WidthCM, HeightCM int64
}

type rawAddress struct {
	Province *string `json:"province"`
	District *string `json:"district"`
	Ward     *string `json:"ward"`
}

type rawOrder struct {
	ID        *string         `json:"order_id"`
	CreatedAt *string         `json:"created_at"`
	From      *rawAddress     `json:"from"`
	To        *rawAddress     `json:"to"`
	WeightG   json.RawMessage `json:"weight_g"`
	LengthCM  json.RawMessage `json:"length_cm"`
	WidthCM   json.RawMessage `json:"width_cm"`
	HeightCM  json.RawMessage `json:"height_cm"`
}

// Parse reads one line. It fails only when the line breaks what README 2.7
// promises: valid JSON with order_id, a real created_at, and from and to with
// a province.
func Parse(line []byte) (Order, error) {
	var r rawOrder
	if err := json.Unmarshal(line, &r); err != nil {
		return Order{}, err
	}
	if r.ID == nil || r.CreatedAt == nil || r.From == nil || r.To == nil || r.From.Province == nil || r.To.Province == nil {
		return Order{}, errors.New("order_id, created_at, from.province and to.province are required")
	}
	day, err := date.Parse(*r.CreatedAt)
	if err != nil {
		return Order{}, fmt.Errorf("created_at %q: %w", *r.CreatedAt, err)
	}
	o := Order{ID: *r.ID, Date: day, From: address(r.From), To: address(r.To)}
	o.WeightG, o.WeightOK = positiveWhole(r.WeightG)

	dims := []json.RawMessage{r.LengthCM, r.WidthCM, r.HeightCM}
	for _, d := range dims {
		if present(d) {
			o.HasDims = true
		}
	}
	o.DimsOK = true
	if o.HasDims {
		var ok [3]bool
		o.LengthCM, ok[0] = positiveWhole(r.LengthCM)
		o.WidthCM, ok[1] = positiveWhole(r.WidthCM)
		o.HeightCM, ok[2] = positiveWhole(r.HeightCM)
		o.DimsOK = ok[0] && ok[1] && ok[2]
	}
	return o, nil
}

func address(r *rawAddress) Address {
	a := Address{Province: names.Normalize(*r.Province)}
	if r.District != nil && strings.TrimSpace(*r.District) != "" {
		a.District, a.HasDistrict = names.Normalize(*r.District), true
	}
	if r.Ward != nil && strings.TrimSpace(*r.Ward) != "" {
		a.Ward, a.HasWard = names.Normalize(*r.Ward), true
	}
	return a
}

// present is true for a key that is there and not null (I-03).
func present(raw json.RawMessage) bool {
	raw = bytes.TrimSpace(raw)
	return len(raw) > 0 && string(raw) != "null"
}

// positiveWhole accepts only a JSON number whose exact value is a positive
// integer (README 2.7, I-02). Strings, booleans, null and missing keys fail.
func positiveWhole(raw json.RawMessage) (int64, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || !(raw[0] == '-' || raw[0] >= '0' && raw[0] <= '9') {
		return 0, false
	}
	v, whole := num.ParseWhole(string(raw))
	if !whole || v <= 0 {
		return 0, false
	}
	return v, true
}
