package dataset

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mergerday/internal/date"
	"mergerday/internal/names"
)

var n = names.Normalize

const exampleData = "../../data"

// copyData copies the example data folder so a test can change one file.
func copyData(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	entries, err := os.ReadDir(exampleData)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(exampleData, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// edit replaces old with new in one file of a data folder; old must be there.
func edit(t *testing.T, dir, file, old, new string) {
	t.Helper()
	path := filepath.Join(dir, file)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), old) {
		t.Fatalf("%s does not contain %q", file, old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, dir string) *Data {
	t.Helper()
	data, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func mustFail(t *testing.T, dir, why string) {
	t.Helper()
	if _, err := Load(dir); err == nil {
		t.Fatalf("want a load error: %s", why)
	} else {
		t.Logf("%s → %v", why, err)
	}
}

func TestLoadExampleFees(t *testing.T) {
	f := load(t, exampleData).Fees
	if f.FirstBlockG != 1000 || f.ExtraBlockG != 500 {
		t.Errorf("blocks %d/%d", f.FirstBlockG, f.ExtraBlockG)
	}
	if got, want := f.Lanes["SAME_REGION"], (Lane{FirstBlock: 30000, PerExtraBlock: 5000, Vehicle: "truck", TransitDays: 2}); got != want {
		t.Errorf("SAME_REGION = %+v, want %+v", got, want)
	}
	if got, want := f.Lanes["LOCAL"], (Lane{FirstBlock: 15000, PerExtraBlock: 3000, Vehicle: "motorbike", TransitDays: 0}); got != want {
		t.Errorf("LOCAL = %+v, want %+v", got, want)
	}
	if got, want := f.Fuel["motorbike"], (Fuel{Type: "petrol", ReferencePrice: 20000}); got != want {
		t.Errorf("motorbike fuel = %+v", got)
	}
	if got, want := f.Fuel["truck"], (Fuel{Type: "diesel", ReferencePrice: 18000}); got != want {
		t.Errorf("truck fuel = %+v", got)
	}
	if f.SurchargePercentPerStep != 3 || f.CapPercent != 15 {
		t.Errorf("surcharge %d%%, cap %d%%", f.SurchargePercentPerStep, f.CapPercent)
	}
}

func TestLoadExampleFuelBoards(t *testing.T) {
	data := load(t, exampleData)
	cases := []struct {
		on, fuel string
		want     int64
	}{
		{"2025-06-30", "diesel", 19707}, // order-0001
		{"2025-07-07", "petrol", 19906}, // order-0007
		{"2025-09-08", "petrol", 21150}, // order-0018
		{"2025-08-31", "diesel", 20480}, // order-0018 dated 08-31
	}
	for _, c := range cases {
		board, ok := data.Fuel.LatestOnOrBefore(d(t, c.on))
		if !ok || board[c.fuel] != c.want {
			t.Errorf("%s %s = %d, %v; want %d", c.on, c.fuel, board[c.fuel], ok, c.want)
		}
	}
	if _, ok := data.Fuel.LatestOnOrBefore(d(t, "2025-06-20")); ok {
		t.Error("order-0004 (06-20) must find no fuel board")
	}
}

func TestLoadExampleCapacityInGrams(t *testing.T) {
	data := load(t, exampleData)
	before, ok := data.Capacity.LatestOnOrBefore(d(t, "2025-06-30"))
	if !ok {
		t.Fatal("no capacity board on 2025-06-30")
	}
	if got := before["motorbike"][n("Bình Dương")]; got != 20000 {
		t.Errorf("Bình Dương on 06-30 = %d g, want 20000", got)
	}
	if got := before["truck"][n("Nam")]; got != 100000 {
		t.Errorf("Nam on 06-30 = %d g, want 100000", got)
	}
	after, _ := data.Capacity.LatestOnOrBefore(d(t, "2025-07-01"))
	if _, ok := after["motorbike"][n("Bình Dương")]; ok {
		t.Error("Bình Dương hub is retired on 07-01")
	}
	if got := after["motorbike"][n("Hồ Chí Minh")]; got != 80000 {
		t.Errorf("Hồ Chí Minh on 07-01 = %d g, want 80000", got)
	}
}

func TestLoadExampleProvincesAndRegions(t *testing.T) {
	data := load(t, exampleData)
	for _, p := range []string{"Hồ Chí Minh", "TP. Hồ Chí Minh", "Bình Dương", "Bà Rịa - Vũng Tàu", "Cà Mau"} {
		if !data.KnownProvince(n(p)) {
			t.Errorf("%s must be known", p)
		}
	}
	for _, p := range []string{"HCM", "Sài Gòn", "Vũng Tàu"} {
		if data.KnownProvince(n(p)) {
			t.Errorf("%s must be unknown", p)
		}
	}
	if r, ok := data.Region(n("Hồ Chí Minh")); !ok || r != n("Nam") {
		t.Errorf("region of Hồ Chí Minh = %q, %v", r, ok)
	}
	if r, ok := data.Region(n("Đà Nẵng")); !ok || r != n("Trung") {
		t.Errorf("region of Đà Nẵng = %q, %v", r, ok)
	}
}

func TestLoadExampleMapping(t *testing.T) {
	m := load(t, exampleData).Mapping
	if m.Date != d(t, "2025-07-01") {
		t.Errorf("merger date %s", m.Date)
	}
	got, ok := m.Convert(n("Bình Dương"), n("Thủ Dầu Một"), n("Phú Cường"))
	if want := (Address{Province: n("Hồ Chí Minh"), Ward: n("Thủ Dầu Một")}); !ok || got != want {
		t.Errorf("Phú Cường → %+v, %v; want %+v", got, ok, want)
	}
	if _, ok := m.Convert(n("Bình Dương"), n("Thuận An"), n("Lái Thiêu")); ok {
		t.Error("Lái Thiêu is not in the mapping")
	}
	depots := map[Address]string{
		{Province: n("Hồ Chí Minh"), Ward: n("Thủ Dầu Một")}: n("Bình Dương"),
		{Province: n("Hồ Chí Minh"), Ward: n("Sài Gòn")}:     n("Hồ Chí Minh"),
		{Province: n("Đồng Nai"), Ward: n("Bình Phước")}:     n("Bình Phước"),
		{Province: n("Đà Nẵng"), Ward: n("Hội An")}:          n("Quảng Nam"),
		{Province: n("Hồ Chí Minh"), Ward: n("Tân Hưng")}:    n("Hồ Chí Minh"),
	}
	for a, want := range depots {
		if got, ok := m.Depot(a); !ok || got != want {
			t.Errorf("depot of %+v = %q, %v; want %q", a, got, ok, want)
		}
	}
	if _, ok := m.Depot(Address{Province: n("Bình Dương"), Ward: n("Phú Cường")}); ok {
		t.Error("Phú Cường, Bình Dương is not a new address")
	}
	for old, want := range map[string]string{"Bình Dương": "Hồ Chí Minh", "Quảng Nam": "Đà Nẵng", "Kiên Giang": "An Giang", "Hà Nội": "Hà Nội", "Cà Mau": "Cà Mau"} {
		if got := m.NewProvince(n(old)); got != n(want) {
			t.Errorf("new province of %s = %q, want %q", old, got, n(want))
		}
	}
}

func TestLoadExampleRoads(t *testing.T) {
	r := load(t, exampleData).Roads
	if r.Date != d(t, "2025-09-01") || r.MotorbikeMaxKm != 35 || r.ExtraDayKm != 500 {
		t.Errorf("roads %s, %d km, %d km", r.Date, r.MotorbikeMaxKm, r.ExtraDayKm)
	}
	if len(r.Roads) != 22 {
		t.Fatalf("%d roads, want 22", len(r.Roads))
	}
	if want := (Road{From: n("Hà Nội"), To: n("Ninh Bình"), Km: 95}); r.Roads[0] != want {
		t.Errorf("first road %+v", r.Roads[0])
	}
}

func TestLoadTheLoadTestData(t *testing.T) {
	data := load(t, "../../../load/data")
	c, _ := data.Capacity.LatestOnOrBefore(d(t, "2025-11-11"))
	if got := c["motorbike"][n("Hồ Chí Minh")]; got != 87000000 {
		t.Errorf("Hồ Chí Minh = %d g, want 87,000,000", got)
	}
	f, _ := data.Fuel.LatestOnOrBefore(d(t, "2025-11-11"))
	if f["petrol"] != 22300 {
		t.Errorf("petrol on 11-11 = %d", f["petrol"])
	}
}

func TestLoadKeepsFractionalKilogramsThatAreWholeGrams(t *testing.T) {
	dir := copyData(t)
	edit(t, dir, "capacity.json", `"Bình Dương": 20`, `"Bình Dương": 1.5`)
	c, _ := load(t, dir).Capacity.LatestOnOrBefore(d(t, "2025-06-30"))
	if got := c["motorbike"][n("Bình Dương")]; got != 1500 {
		t.Errorf("1.5 kg = %d g", got)
	}
}

func TestLoadSortsBoardsByDate(t *testing.T) {
	dir := copyData(t)
	raw, _ := os.ReadFile(filepath.Join(dir, "fuel-prices.json"))
	s := string(raw)
	// Move the first board to the end.
	first := s[strings.Index(s, "{") : strings.Index(s, "},")+1]
	s = strings.Replace(s, first+",", "", 1)
	s = strings.Replace(s, "}\n]", "},\n"+first+"\n]", 1)
	if err := os.WriteFile(filepath.Join(dir, "fuel-prices.json"), []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	f, ok := load(t, dir).Fuel.LatestOnOrBefore(d(t, "2025-06-30"))
	if !ok || f["diesel"] != 19707 {
		t.Errorf("06-30 diesel = %d, %v", f["diesel"], ok)
	}
}

func TestLoadAcceptsMappingColumnsInAnyOrder(t *testing.T) {
	dir := copyData(t)
	csv := "effective_from,new_ward,new_province,old_ward,old_district,old_province\n" +
		"2025-07-01,Thủ Dầu Một,Hồ Chí Minh,Phú Cường,Thủ Dầu Một,Bình Dương\n"
	if err := os.WriteFile(filepath.Join(dir, "mapping.csv"), []byte(csv), 0o644); err != nil {
		t.Fatal(err)
	}
	m := load(t, dir).Mapping
	if _, ok := m.Convert(n("Bình Dương"), n("Thủ Dầu Một"), n("Phú Cường")); !ok {
		t.Error("row not loaded")
	}
}

func TestLoadAcceptsAnEmptyMapping(t *testing.T) {
	dir := copyData(t)
	if err := os.WriteFile(filepath.Join(dir, "mapping.csv"), []byte("old_province,old_district,old_ward,new_province,new_ward,effective_from\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if m := load(t, dir).Mapping; m.Date != date.Never {
		t.Errorf("no rows means no merger, got %s", m.Date)
	}
}

func TestLoadRejectsBrokenData(t *testing.T) {
	cases := []struct {
		why            string
		file, old, new string
	}{
		{"merger dates differ", "mapping.csv", "Bến Thành,2025-07-01", "Bến Thành,2025-07-02"},
		{"capacity is not a whole number of grams", "capacity.json", `"Bình Dương": 20`, `"Bình Dương": 0.0005`},
		{"capacity is not a number", "capacity.json", `"Bình Dương": 20`, `"Bình Dương": "20"`},
		{"two fuel boards on one date", "fuel-prices.json", `"effective_from": "2025-07-03"`, `"effective_from": "2025-06-26"`},
		{"fuel board without diesel", "fuel-prices.json", `"diesel": 18408`, `"gas": 18408`},
		{"fuel price is a fraction", "fuel-prices.json", `"petrol": 19906`, `"petrol": 19906.5`},
		{"lane with an unknown vehicle", "fees.json", `"vehicle": "truck",
      "transit_days": 3`, `"vehicle": "drone",
      "transit_days": 3`},
		{"lane missing", "fees.json", `"LOCAL"`, `"NEARBY"`},
		{"province without a region", "regions.json", `"Cà Mau": "Nam"`, `"Cà Mâu": "Nam"`},
		{"mapping province unknown", "mapping.csv", "Kiên Giang,Phú Quốc", "Kien Giang,Phú Quốc"},
		{"old province goes to two new provinces", "mapping.csv", "Hồ Chí Minh,Quận 7,Tân Phong,Hồ Chí Minh", "Hồ Chí Minh,Quận 7,Tân Phong,Đồng Nai"},
		{"new ward from two old provinces", "mapping.csv", "Bình Phước,Đồng Xoài,Tân Phú,Đồng Nai,Bình Phước", "Bình Phước,Đồng Xoài,Tân Phú,Đồng Nai,Trấn Biên"},
		{"capacity board without the truck hubs", "capacity.json", `"truck_kg_per_day"`, `"van_kg_per_day"`},
		{"negative road length", "roads.json", `"km": 95}`, `"km": -95}`},
		{"bad merger date", "mapping.csv", "Phú Cường,Hồ Chí Minh,Thủ Dầu Một,2025-07-01", "Phú Cường,Hồ Chí Minh,Thủ Dầu Một,2025-7-1"},
	}
	for _, c := range cases {
		t.Run(c.why, func(t *testing.T) {
			dir := copyData(t)
			edit(t, dir, c.file, c.old, c.new)
			mustFail(t, dir, c.why)
		})
	}
}

func TestLoadRejectsAMissingFile(t *testing.T) {
	for _, f := range []string{"fees.json", "provinces.json", "regions.json", "fuel-prices.json", "capacity.json", "mapping.csv", "roads.json"} {
		t.Run(f, func(t *testing.T) {
			dir := copyData(t)
			if err := os.Remove(filepath.Join(dir, f)); err != nil {
				t.Fatal(err)
			}
			mustFail(t, dir, "missing "+f)
		})
	}
}
