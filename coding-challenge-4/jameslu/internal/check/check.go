// Package check verifies invariants over any run of the engine: the input
// orders, the output lines and the data folder, read after the fact. It does
// not price or dispatch again (the independent oracle does that); it checks
// what must hold whatever the order of the input:
//
//   - one output line per input line, with the same order_id;
//   - a repeated order_id prints its first line again with duplicate true;
//   - the shape of each line: key order, whole numbers, a known lane or reason,
//     nulls on a rejected line;
//   - total = base + surcharge rounded half up to 1,000, surcharge within the
//     cap, chargeable weight at least the weight;
//   - pickup on or after the order date; promised = pickup + transit days of
//     the lane + one day per full extra_day_km; distance only from the roads date;
//   - per vehicle, hub and day, the booked weight within that day's board. The
//     hub is worked out here from the order, the vehicle and the pickup day.
package check

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"

	"mergerday/internal/dataset"
	"mergerday/internal/date"
	"mergerday/internal/order"
)

// Keys of an output line, in the brief's order (README 2.7).
var keys = []string{"order_id", "status", "lane", "chargeable_g", "base", "surcharge", "total",
	"distance_km", "pickup_date", "promised_date", "duplicate", "reason"}

var lanes = map[string]bool{"LOCAL": true, "SAME_PROVINCE": true, "SAME_REGION": true, "CROSS_REGION": true}

var reasons = map[string]bool{"NO_PRICE_BOARD": true, "UNKNOWN_PROVINCE": true, "MISSING_DISTRICT": true,
	"BAD_WEIGHT": true, "BAD_DIMENSIONS": true, "UNKNOWN_WARD": true, "UNKNOWN_NEW_ADDRESS": true,
	"NO_ROUTE": true, "TOO_HEAVY": true}

// maxViolations bounds the report; Count still counts them all.
const maxViolations = 50

// Report is the result of one check.
type Report struct {
	Lines, Quoted, Rejected, Duplicates int
	Hubs                                int // hub-days with bookings
	Count                               int // all violations
	Violations                          []string
}

func (r *Report) add(format string, args ...any) {
	r.Count++
	if len(r.Violations) < maxViolations {
		r.Violations = append(r.Violations, fmt.Sprintf(format, args...))
	}
}

type hubDay struct {
	vehicle, hub string
	day          date.Date
}

// line is one output line, decoded.
type line struct {
	raw                                        []byte
	id, status, lane, reason, pickup, promised string
	hasLane, hasReason, hasPickup, hasPromised bool
	nums                                       map[string]int64 // whole-number fields present
	nulls                                      map[string]bool
	duplicate                                  bool
}

// Run checks one run. Blank input lines are skipped, as the engine does (I-17).
func Run(data *dataset.Data, orders, quotes io.Reader) (Report, error) {
	var r Report
	in := bufio.NewScanner(orders)
	in.Buffer(make([]byte, 1<<16), 1<<24)
	out := bufio.NewScanner(quotes)
	out.Buffer(make([]byte, 1<<16), 1<<24)

	first := map[string][]byte{} // first line per order_id, with duplicate false
	firstLine := map[string]int{}
	booked := map[hubDay]int64{}
	nOrders := 0
	for in.Scan() {
		text := bytes.TrimSpace(in.Bytes())
		if len(text) == 0 {
			continue
		}
		nOrders++
		o, err := order.Parse(text)
		if err != nil {
			return r, fmt.Errorf("order %d: %w", nOrders, err)
		}
		if !out.Scan() {
			continue
		}
		r.Lines++
		n := r.Lines
		raw := append([]byte(nil), bytes.TrimSpace(out.Bytes())...)
		l, err := decode(raw)
		if err != nil {
			r.add("line %d: %v", n, err)
			continue
		}
		if l.id != o.ID {
			r.add("line %d: order_id %q, order has %q", n, l.id, o.ID)
		}

		// Duplicates: the first line again, only the flag changes.
		if prev, seen := first[o.ID]; seen {
			r.Duplicates++
			if !l.duplicate {
				r.add("line %d: duplicate false on a repeat of %s", n, o.ID)
			} else if !bytes.Equal(asFirst(raw), prev) {
				r.add("line %d: differs from line %d, the first %s", n, firstLine[o.ID], o.ID)
			}
			continue
		}
		if l.duplicate {
			r.add("line %d: duplicate true on the first %s", n, o.ID)
		}
		first[o.ID] = asFirst(raw)
		firstLine[o.ID] = n

		switch l.status {
		case "rejected":
			r.Rejected++
			checkRejected(&r, n, l)
		case "quoted":
			r.Quoted++
			if hd, g, ok := checkQuoted(&r, n, data, o, l); ok {
				booked[hd] += g
			}
		default:
			r.add("line %d: unknown status %q", n, l.status)
		}
	}
	if err := in.Err(); err != nil {
		return r, err
	}
	for out.Scan() {
		if len(bytes.TrimSpace(out.Bytes())) > 0 {
			r.Lines++
		}
	}
	if err := out.Err(); err != nil {
		return r, err
	}
	if r.Lines != nOrders {
		r.add("%d output lines for %d orders", r.Lines, nOrders)
	}

	// Capacity, in a stable order so the report is the same every run.
	days := make([]hubDay, 0, len(booked))
	for hd := range booked {
		days = append(days, hd)
	}
	sort.Slice(days, func(i, j int) bool {
		a, b := days[i], days[j]
		if a.day != b.day {
			return a.day < b.day
		}
		if a.vehicle != b.vehicle {
			return a.vehicle < b.vehicle
		}
		return a.hub < b.hub
	})
	r.Hubs = len(days)
	for _, hd := range days {
		board, _ := data.Capacity.LatestOnOrBefore(hd.day)
		room, listed := board[hd.vehicle][hd.hub]
		if !listed {
			r.add("%s hub %s on %s: not on that day's capacity board", hd.vehicle, hd.hub, hd.day)
		} else if booked[hd] > room {
			r.add("%s hub %s on %s: booked %d g, capacity %d g", hd.vehicle, hd.hub, hd.day, booked[hd], room)
		}
	}
	return r, nil
}

// asFirst is a line with its duplicate flag set to false, for comparison.
func asFirst(raw []byte) []byte {
	return bytes.Replace(raw, []byte(`"duplicate": true`), []byte(`"duplicate": false`), 1)
}

func checkRejected(r *Report, n int, l line) {
	for _, k := range []string{"lane", "chargeable_g", "base", "surcharge", "total", "distance_km", "pickup_date", "promised_date"} {
		if !l.nulls[k] {
			r.add("line %d: rejected with %s", n, k)
		}
	}
	if !l.hasReason || !reasons[l.reason] {
		r.add("line %d: unknown reason %q", n, l.reason)
	}
}

// checkQuoted checks one first quote and returns the hub-day it books.
func checkQuoted(r *Report, n int, data *dataset.Data, o order.Order, l line) (hubDay, int64, bool) {
	if l.hasReason {
		r.add("line %d: quoted with a reason", n)
	}
	if !l.hasLane || !lanes[l.lane] {
		r.add("line %d: unknown lane %q", n, l.lane)
		return hubDay{}, 0, false
	}
	for _, k := range []string{"chargeable_g", "base", "surcharge", "total"} {
		if _, ok := l.nums[k]; !ok {
			r.add("line %d: %s is not a whole number", n, k)
			return hubDay{}, 0, false
		}
	}
	g, base, sur, total := l.nums["chargeable_g"], l.nums["base"], l.nums["surcharge"], l.nums["total"]
	if want := (base + sur + 500) / 1000 * 1000; total != want {
		r.add("line %d: total %d is not base %d + surcharge %d rounded half up", n, total, base, sur)
	}
	if sur < 0 || sur*100 > base*data.Fees.CapPercent {
		r.add("line %d: surcharge %d above the cap of %d %% of %d", n, sur, data.Fees.CapPercent, base)
	}
	if g < o.WeightG {
		r.add("line %d: chargeable %d below the weight %d", n, g, o.WeightG)
	}

	pickup, err1 := date.Parse(l.pickup)
	promised, err2 := date.Parse(l.promised)
	if !l.hasPickup || !l.hasPromised || err1 != nil || err2 != nil {
		r.add("line %d: pickup or promised date is not a date", n)
		return hubDay{}, 0, false
	}
	if pickup < o.Date {
		r.add("line %d: pickup %s before the order date %s", n, pickup, o.Date)
	}

	lane := data.Fees.Lanes[l.lane]
	vehicle := lane.Vehicle
	days := lane.TransitDays
	km, hasKm := l.nums["distance_km"]
	switch {
	case o.Date < data.Roads.Date && !l.nulls["distance_km"]:
		r.add("line %d: distance before the roads date", n)
	case o.Date >= data.Roads.Date && !hasKm:
		r.add("line %d: no distance on or after the roads date", n)
	case hasKm:
		vehicle = "truck"
		if km <= data.Roads.MotorbikeMaxKm {
			vehicle = "motorbike"
		}
		days += int(km / data.Roads.ExtraDayKm)
	}
	if want := pickup.AddDays(days); promised != want {
		r.add("line %d: promised %s, want %s", n, promised, want)
	}
	return hubDay{vehicle: vehicle, hub: hubOf(data, o, vehicle, pickup), day: pickup}, g, true
}

// hubOf is the hub an order leaves from on its pickup day (README 2.3.1,
// 2.4.6): a truck from the region of its origin, a motorbike from its origin
// province as it is on that day.
func hubOf(data *dataset.Data, o order.Order, vehicle string, day date.Date) string {
	province := o.From.Province
	if o.Date >= data.Mapping.Date && o.From.HasDistrict {
		if a, ok := data.Mapping.Convert(o.From.Province, o.From.District, o.From.Ward); ok {
			province = a.Province
		}
	}
	if vehicle == "truck" {
		region, _ := data.Region(province)
		return region
	}
	if day >= data.Mapping.Date {
		return data.Mapping.NewProvince(province)
	}
	return province
}

// decode reads an output line and checks its key order and value types.
func decode(raw []byte) (line, error) {
	l := line{raw: raw, nums: map[string]int64{}, nulls: map[string]bool{}}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return l, fmt.Errorf("not a JSON object")
	}
	var got []string
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return l, err
		}
		k := t.(string)
		got = append(got, k)
		var v any
		if err := dec.Decode(&v); err != nil {
			return l, err
		}
		switch x := v.(type) {
		case nil:
			l.nulls[k] = true
		case json.Number:
			if i, err := strconv.ParseInt(string(x), 10, 64); err == nil {
				l.nums[k] = i
			}
		case bool:
			if k == "duplicate" {
				l.duplicate = x
			}
		case string:
			switch k {
			case "order_id":
				l.id = x
			case "status":
				l.status = x
			case "lane":
				l.lane, l.hasLane = x, true
			case "reason":
				l.reason, l.hasReason = x, true
			case "pickup_date":
				l.pickup, l.hasPickup = x, true
			case "promised_date":
				l.promised, l.hasPromised = x, true
			}
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(keys) {
		return l, fmt.Errorf("key order %v, want %v", got, keys)
	}
	return l, nil
}
