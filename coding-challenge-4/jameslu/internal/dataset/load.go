// Package dataset loads a data folder once and checks it (I-18). Every name
// is stored normalised, so lookups take names.Normalize output.
package dataset

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"mergerday/internal/date"
	"mergerday/internal/names"
	"mergerday/internal/num"
)

// LaneNames are the four lanes of README 2.2.1. The names come from the brief;
// their fees, vehicles and transit days come from fees.json.
var LaneNames = []string{"LOCAL", "SAME_PROVINCE", "SAME_REGION", "CROSS_REGION"}

// Lane is the fee row of one lane.
type Lane struct {
	FirstBlock    int64
	PerExtraBlock int64
	Vehicle       string
	TransitDays   int
}

// Fuel is the fuel setting of one vehicle.
type Fuel struct {
	Type           string // the key of its price in fuel-prices.json
	ReferencePrice int64
}

// Fees is fees.json.
type Fees struct {
	FirstBlockG             int64
	ExtraBlockG             int64
	Lanes                   map[string]Lane
	Fuel                    map[string]Fuel // by vehicle
	SurchargePercentPerStep int64
	CapPercent              int64
}

// FuelPrices maps a fuel type to its price in VND.
type FuelPrices map[string]int64

// Capacity maps a vehicle to its hubs and their daily room in grams.
type Capacity map[string]map[string]int64

// Address is a new-format address: province and ward.
type Address struct{ Province, Ward string }

type oldKey struct{ province, district, ward string }

// Mapping is mapping.csv: old wards to new wards from the merger date.
type Mapping struct {
	Date        date.Date // the merger date; Never when the file has no rows
	old         map[oldKey]Address
	depot       map[Address]string // new address → old province of its wards
	newProvince map[string]string  // old province → new province
}

// Convert returns the new address of an old (province, district, ward).
func (m Mapping) Convert(province, district, ward string) (Address, bool) {
	a, ok := m.old[oldKey{province, district, ward}]
	return a, ok
}

// Depot returns the old province whose wards became the new address; ok is
// false when the address is not a new address of the mapping.
func (m Mapping) Depot(a Address) (string, bool) {
	p, ok := m.depot[a]
	return p, ok
}

// NewProvince returns the province an old province became; a province with no
// rows keeps itself (I-06).
func (m Mapping) NewProvince(old string) string {
	if p, ok := m.newProvince[old]; ok {
		return p
	}
	return old
}

// Road joins two depots, both ways.
type Road struct {
	From, To string
	Km       int64
}

// Roads is roads.json.
type Roads struct {
	Date           date.Date // the distance rule starts on this date
	MotorbikeMaxKm int64
	ExtraDayKm     int64
	Roads          []Road
}

// Data is one data folder, loaded once per run.
type Data struct {
	Fees     Fees
	Fuel     Boards[FuelPrices]
	Capacity Boards[Capacity]
	Mapping  Mapping
	Roads    Roads

	provinces map[string]bool
	regions   map[string]string
}

// KnownProvince reports whether a normalised name is in provinces.json.
func (d *Data) KnownProvince(p string) bool { return d.provinces[p] }

// Region returns the normalised region of a normalised province.
func (d *Data) Region(p string) (string, bool) {
	r, ok := d.regions[p]
	return r, ok
}

// Load reads and checks every file of a data folder.
func Load(dir string) (*Data, error) {
	d := &Data{}
	steps := []struct {
		file string
		load func(string) error
	}{
		{"fees.json", d.loadFees},
		{"provinces.json", d.loadProvinces},
		{"regions.json", d.loadRegions},
		{"fuel-prices.json", d.loadFuel},
		{"capacity.json", d.loadCapacity},
		{"mapping.csv", d.loadMapping},
		{"roads.json", d.loadRoads},
	}
	for _, s := range steps {
		if err := s.load(filepath.Join(dir, s.file)); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Join(dir, s.file), err)
		}
	}
	return d, nil
}

func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// whole reads a JSON number that must be a non-negative whole number after
// scaling by 10^scale.
func whole(raw json.RawMessage, what string, scale int) (int64, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || !(raw[0] == '-' || raw[0] >= '0' && raw[0] <= '9') {
		return 0, fmt.Errorf("%s: %s is not a number", what, raw)
	}
	v, ok := num.ParseWholeScaled(string(raw), scale)
	if !ok {
		if scale == 3 {
			return 0, fmt.Errorf("%s: %s kg is not a whole number of grams", what, raw)
		}
		return 0, fmt.Errorf("%s: %s is not a whole number", what, raw)
	}
	if v < 0 {
		return 0, fmt.Errorf("%s: %s is negative", what, raw)
	}
	return v, nil
}

func (d *Data) loadFees(path string) error {
	var f struct {
		FirstBlockG json.RawMessage `json:"first_block_g"`
		ExtraBlockG json.RawMessage `json:"extra_block_g"`
		Lanes       map[string]struct {
			FirstBlock    json.RawMessage `json:"first_block"`
			PerExtraBlock json.RawMessage `json:"per_extra_block"`
			Vehicle       string          `json:"vehicle"`
			TransitDays   json.RawMessage `json:"transit_days"`
		} `json:"lanes"`
		Fuel map[string]struct {
			Type           string          `json:"type"`
			ReferencePrice json.RawMessage `json:"reference_price"`
		} `json:"fuel"`
		SurchargePercentPerStep json.RawMessage `json:"surcharge_percent_per_step"`
		CapPercent              json.RawMessage `json:"cap_percent"`
	}
	if err := readJSON(path, &f); err != nil {
		return err
	}
	var errs []error
	get := func(raw json.RawMessage, what string) int64 {
		v, err := whole(raw, what, 0)
		errs = append(errs, err)
		return v
	}
	fees := Fees{
		FirstBlockG:             get(f.FirstBlockG, "first_block_g"),
		ExtraBlockG:             get(f.ExtraBlockG, "extra_block_g"),
		SurchargePercentPerStep: get(f.SurchargePercentPerStep, "surcharge_percent_per_step"),
		CapPercent:              get(f.CapPercent, "cap_percent"),
		Lanes:                   map[string]Lane{},
		Fuel:                    map[string]Fuel{},
	}
	for vehicle, fu := range f.Fuel {
		if fu.Type == "" {
			errs = append(errs, fmt.Errorf("fuel.%s: no type", vehicle))
		}
		fees.Fuel[vehicle] = Fuel{Type: fu.Type, ReferencePrice: get(fu.ReferencePrice, "fuel."+vehicle+".reference_price")}
	}
	for _, name := range LaneNames {
		l, ok := f.Lanes[name]
		if !ok {
			errs = append(errs, fmt.Errorf("lanes: %s is missing", name))
			continue
		}
		if _, ok := fees.Fuel[l.Vehicle]; !ok {
			errs = append(errs, fmt.Errorf("lanes.%s: vehicle %q has no fuel setting", name, l.Vehicle))
		}
		fees.Lanes[name] = Lane{
			FirstBlock:    get(l.FirstBlock, "lanes."+name+".first_block"),
			PerExtraBlock: get(l.PerExtraBlock, "lanes."+name+".per_extra_block"),
			Vehicle:       l.Vehicle,
			TransitDays:   int(get(l.TransitDays, "lanes."+name+".transit_days")),
		}
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	if fees.FirstBlockG == 0 || fees.ExtraBlockG == 0 {
		return errors.New("block sizes must be positive")
	}
	d.Fees = fees
	return nil
}

func (d *Data) loadProvinces(path string) error {
	var list []string
	if err := readJSON(path, &list); err != nil {
		return err
	}
	d.provinces = make(map[string]bool, len(list))
	for _, p := range list {
		d.provinces[names.Normalize(p)] = true
	}
	return nil
}

func (d *Data) loadRegions(path string) error {
	var m map[string]string
	if err := readJSON(path, &m); err != nil {
		return err
	}
	d.regions = make(map[string]string, len(m))
	for p, r := range m {
		d.regions[names.Normalize(p)] = names.Normalize(r)
	}
	for p := range d.provinces {
		if _, ok := d.regions[p]; !ok {
			return fmt.Errorf("province %q has no region", p)
		}
	}
	return nil
}

func boardDate(b map[string]json.RawMessage, i int) (date.Date, error) {
	var s string
	if err := json.Unmarshal(b["effective_from"], &s); err != nil {
		return 0, fmt.Errorf("board %d: effective_from: %w", i+1, err)
	}
	from, err := date.Parse(s)
	if err != nil {
		return 0, fmt.Errorf("board %d: effective_from %q: %w", i+1, s, err)
	}
	return from, nil
}

func (d *Data) loadFuel(path string) error {
	var raw []map[string]json.RawMessage
	if err := readJSON(path, &raw); err != nil {
		return err
	}
	boards := make([]Board[FuelPrices], 0, len(raw))
	for i, b := range raw {
		from, err := boardDate(b, i)
		if err != nil {
			return err
		}
		prices := FuelPrices{}
		for _, fu := range d.Fees.Fuel {
			v, ok := b[fu.Type]
			if !ok {
				return fmt.Errorf("board %s: no %s price", from, fu.Type)
			}
			if prices[fu.Type], err = whole(v, fmt.Sprintf("board %s: %s", from, fu.Type), 0); err != nil {
				return err
			}
		}
		boards = append(boards, Board[FuelPrices]{From: from, Value: prices})
	}
	var err error
	d.Fuel, err = NewBoards(boards)
	return err
}

func (d *Data) loadCapacity(path string) error {
	var raw []map[string]json.RawMessage
	if err := readJSON(path, &raw); err != nil {
		return err
	}
	boards := make([]Board[Capacity], 0, len(raw))
	for i, b := range raw {
		from, err := boardDate(b, i)
		if err != nil {
			return err
		}
		capacity := Capacity{}
		for vehicle := range d.Fees.Fuel {
			key := vehicle + "_kg_per_day"
			var hubs map[string]json.RawMessage
			if err := json.Unmarshal(b[key], &hubs); err != nil || hubs == nil {
				return fmt.Errorf("board %s: no %s", from, key)
			}
			capacity[vehicle] = make(map[string]int64, len(hubs))
			for hub, kg := range hubs {
				g, err := whole(kg, fmt.Sprintf("board %s: %s.%s", from, key, hub), 3)
				if err != nil {
					return err
				}
				capacity[vehicle][names.Normalize(hub)] = g
			}
		}
		boards = append(boards, Board[Capacity]{From: from, Value: capacity})
	}
	var err error
	d.Capacity, err = NewBoards(boards)
	return err
}

func (d *Data) loadMapping(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	header, err := r.Read()
	if err != nil {
		return fmt.Errorf("header: %w", err)
	}
	col := map[string]int{}
	for i, h := range header {
		col[h] = i
	}
	for _, h := range []string{"old_province", "old_district", "old_ward", "new_province", "new_ward", "effective_from"} {
		if _, ok := col[h]; !ok {
			return fmt.Errorf("no column %s", h)
		}
	}

	m := Mapping{Date: date.Never, old: map[oldKey]Address{}, depot: map[Address]string{}, newProvince: map[string]string{}}
	for line := 2; ; line++ {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		field := func(name string) string { return names.Normalize(rec[col[name]]) }
		from, err := date.Parse(rec[col["effective_from"]])
		if err != nil {
			return fmt.Errorf("line %d: effective_from %q: %w", line, rec[col["effective_from"]], err)
		}
		if m.Date != date.Never && from != m.Date {
			return fmt.Errorf("line %d: effective_from %s differs from %s", line, from, m.Date)
		}
		m.Date = from

		key := oldKey{field("old_province"), field("old_district"), field("old_ward")}
		to := Address{Province: field("new_province"), Ward: field("new_ward")}
		for _, p := range []string{key.province, to.Province} {
			if !d.provinces[p] {
				return fmt.Errorf("line %d: province %q is not in provinces.json", line, p)
			}
		}
		if prev, ok := m.old[key]; ok && prev != to {
			return fmt.Errorf("line %d: old ward %v goes to two new wards", line, key)
		}
		m.old[key] = to
		if prev, ok := m.newProvince[key.province]; ok && prev != to.Province {
			return fmt.Errorf("line %d: old province %q goes to %q and %q", line, key.province, prev, to.Province)
		}
		m.newProvince[key.province] = to.Province
		if prev, ok := m.depot[to]; ok && prev != key.province {
			return fmt.Errorf("line %d: new ward %v comes from %q and %q", line, to, prev, key.province)
		}
		m.depot[to] = key.province
	}
	d.Mapping = m
	return nil
}

func (d *Data) loadRoads(path string) error {
	var f struct {
		EffectiveFrom  string          `json:"effective_from"`
		MotorbikeMaxKm json.RawMessage `json:"motorbike_max_km"`
		ExtraDayKm     json.RawMessage `json:"extra_day_km"`
		Roads          []struct {
			From string          `json:"from"`
			To   string          `json:"to"`
			Km   json.RawMessage `json:"km"`
		} `json:"roads"`
	}
	if err := readJSON(path, &f); err != nil {
		return err
	}
	from, err := date.Parse(f.EffectiveFrom)
	if err != nil {
		return fmt.Errorf("effective_from %q: %w", f.EffectiveFrom, err)
	}
	r := Roads{Date: from}
	if r.MotorbikeMaxKm, err = whole(f.MotorbikeMaxKm, "motorbike_max_km", 0); err != nil {
		return err
	}
	if r.ExtraDayKm, err = whole(f.ExtraDayKm, "extra_day_km", 0); err != nil {
		return err
	}
	if r.ExtraDayKm == 0 {
		return errors.New("extra_day_km must be positive")
	}
	for i, road := range f.Roads {
		km, err := whole(road.Km, fmt.Sprintf("road %d (%s – %s)", i+1, road.From, road.To), 0)
		if err != nil {
			return err
		}
		r.Roads = append(r.Roads, Road{From: names.Normalize(road.From), To: names.Normalize(road.To), Km: km})
	}
	d.Roads = r
	return nil
}
