package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"mergerday/internal/dataset"
	"mergerday/internal/date"
	"mergerday/internal/order"
	"mergerday/internal/pricing"
)

// ---- helpers ---------------------------------------------------------------

const exampleData = "../../data"

func newEngine(t *testing.T, dir string) *Engine {
	t.Helper()
	data, err := dataset.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(data)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// old is an old-format address, nw a new-format one.
func old(ward, district, province string) string {
	return fmt.Sprintf(`{"ward": %q, "district": %q, "province": %q}`, ward, district, province)
}

func nw(ward, province string) string {
	return fmt.Sprintf(`{"ward": %q, "province": %q}`, ward, province)
}

// line builds an input line; extra holds more members, such as dimensions.
func line(day string, weight string, from, to string, extra string) string {
	return fmt.Sprintf(`{"order_id": "t", "created_at": %q, "weight_g": %s, "from": %s, "to": %s%s}`, day, weight, from, to, extra)
}

func price(t *testing.T, e *Engine, l string) (Priced, string) {
	t.Helper()
	o, err := order.Parse([]byte(l))
	if err != nil {
		t.Fatalf("%s: %v", l, err)
	}
	return e.Price(o)
}

func wantReason(t *testing.T, e *Engine, why, l, reason string) {
	t.Helper()
	p, got := price(t, e, l)
	if got != reason {
		t.Errorf("%s: got reason %q (%+v), want %q", why, got, p, reason)
	}
}

func wantPriced(t *testing.T, e *Engine, why, l string, want Priced) {
	t.Helper()
	got, reason := price(t, e, l)
	if reason != "" {
		t.Errorf("%s: rejected with %s", why, reason)
		return
	}
	got.Origin = "" // checked by the dispatch tests
	if got != want {
		t.Errorf("%s:\n got %+v\nwant %+v", why, got, want)
	}
}

// Addresses used below.
var (
	phuCuong   = old("Phú Cường", "Thủ Dầu Một", "Bình Dương")
	laiThieu   = old("Lái Thiêu", "Thuận An", "Bình Dương") // not in the mapping
	benNghe    = old("Bến Nghé", "Quận 1", "Hồ Chí Minh")
	benThanh   = old("Bến Thành", "Quận 1", "Hồ Chí Minh")
	tanPhong   = old("Tân Phong", "Quận 7", "Hồ Chí Minh")
	tanQuy     = old("Tân Quy", "Quận 7", "Hồ Chí Minh")
	hangBac    = old("Hàng Bạc", "Hoàn Kiếm", "Hà Nội")
	thuDauMot  = nw("Thủ Dầu Một", "Hồ Chí Minh") // was Phú Cường, Bình Dương
	saiGon     = nw("Sài Gòn", "Hồ Chí Minh")     // was Bến Nghé, Quận 1
	tranBien   = nw("Trấn Biên", "Đồng Nai")
	hoiAn      = nw("Hội An", "Đà Nẵng") // depot Quảng Nam
	haiChau    = nw("Hải Châu", "Đà Nẵng")
	binhPhuoc  = nw("Bình Phước", "Đồng Nai") // depot Bình Phước
	hoanKiem   = nw("Hoàn Kiếm", "Hà Nội")
	phuQuoc    = nw("Phú Quốc", "An Giang") // depot Kiên Giang, no roads
	motorbike  = "motorbike"
	truck      = "truck"
	noDistance = false
)

// ---- 3.1 rule set from the order date --------------------------------------

func TestRulesFollowTheDatesInTheData(t *testing.T) {
	e := newEngine(t, exampleData)
	cases := []struct {
		day                    string
		ok, merged, distanceOn bool
	}{
		{"2025-06-25", false, false, false}, // before the first fuel board
		{"2025-06-26", true, false, false},
		{"2025-06-30", true, false, false},
		{"2025-07-01", true, true, false}, // merger
		{"2025-08-31", true, true, false},
		{"2025-09-01", true, true, true}, // roads
		{"2025-09-02", true, true, true},
	}
	for _, c := range cases {
		day, _ := date.Parse(c.day)
		r, ok := e.RulesFor(day)
		if ok != c.ok || (ok && (r.Merged != c.merged || r.DistanceOn != c.distanceOn)) {
			t.Errorf("%s: ok=%v merged=%v distance=%v; want %v %v %v", c.day, ok, r.Merged, r.DistanceOn, c.ok, c.merged, c.distanceOn)
		}
	}
}

func TestInputChecksRunInOrder(t *testing.T) {
	e := newEngine(t, exampleData)
	noDistrict := `{"ward": "Bến Nghé", "province": "Hồ Chí Minh"}`
	hcm := old("Bến Nghé", "Quận 1", "HCM")
	cases := []struct{ why, line, reason string }{
		{"order-0004: before the first fuel board", line("2025-06-20", "1500", phuCuong, benNghe, ""), NO_PRICE_BOARD},
		{"NO_PRICE_BOARD beats UNKNOWN_PROVINCE", line("2025-06-20", "0", phuCuong, hcm, ""), NO_PRICE_BOARD},
		{"HCM is not Hồ Chí Minh", line("2025-06-30", "1500", phuCuong, hcm, ""), UNKNOWN_PROVINCE},
		{"UNKNOWN_PROVINCE on to beats MISSING_DISTRICT on from", line("2025-06-30", "0", noDistrict, hcm, ""), UNKNOWN_PROVINCE},
		{"UNKNOWN_PROVINCE after the merger too", line("2025-07-07", "1500", nw("Sài Gòn", "Sài Gòn"), saiGon, ""), UNKNOWN_PROVINCE},
		{"MISSING_DISTRICT on from", line("2025-06-30", "1500", noDistrict, benNghe, ""), MISSING_DISTRICT},
		{"MISSING_DISTRICT on to", line("2025-06-30", "1500", benNghe, noDistrict, ""), MISSING_DISTRICT},
		{"empty district is missing", line("2025-06-30", "1500", benNghe, old("Bến Nghé", " ", "Hồ Chí Minh"), ""), MISSING_DISTRICT},
		{"MISSING_DISTRICT beats BAD_WEIGHT", line("2025-06-30", "-1", noDistrict, benNghe, ""), MISSING_DISTRICT},
		{"BAD_WEIGHT", line("2025-06-30", `"1500"`, benNghe, benThanh, ""), BAD_WEIGHT},
		{"BAD_WEIGHT beats BAD_DIMENSIONS", line("2025-06-30", "1.5", benNghe, benThanh, `, "length_cm": 30`), BAD_WEIGHT},
		{"BAD_DIMENSIONS", line("2025-06-30", "1500", benNghe, benThanh, `, "length_cm": 30, "width_cm": 20`), BAD_DIMENSIONS},
		{"BAD_WEIGHT beats UNKNOWN_WARD after the merger", line("2025-07-07", "0", laiThieu, benNghe, ""), BAD_WEIGHT},
		{"BAD_DIMENSIONS beats UNKNOWN_NEW_ADDRESS", line("2025-07-07", "1500", nw("Bến Nghé", "Hồ Chí Minh"), benNghe, `, "height_cm": 0`), BAD_DIMENSIONS},
	}
	for _, c := range cases {
		wantReason(t, e, c.why, c.line, c.reason)
	}
}

func TestPricedOnTheFirstFuelBoardDate(t *testing.T) {
	e := newEngine(t, exampleData)
	if _, reason := price(t, e, line("2025-06-26", "1500", phuCuong, benNghe, "")); reason != "" {
		t.Fatalf("dated on the first board: %s", reason)
	}
}

// ---- pricing before the merger ---------------------------------------------

func TestPricingBeforeTheMerger(t *testing.T) {
	e := newEngine(t, exampleData)
	cases := []struct {
		why  string
		line string
		want Priced
	}{
		{"order-0001", line("2025-06-30", "1500", phuCuong, benNghe, ""),
			Priced{Lane: pricing.SAME_REGION, Vehicle: truck, ChargeableG: 1500, Base: 35000, Surcharge: 1050, Total: 36000, TransitDays: 2}},
		{"order-0002: Q.1 and TP Hồ Chí Minh", line("2025-06-30", "800", benNghe, old("Bến Thành", "Q.1", "TP Hồ Chí Minh"), ""),
			Priced{Lane: pricing.LOCAL, Vehicle: motorbike, ChargeableG: 800, Base: 15000, Surcharge: 450, Total: 15000, TransitDays: 0}},
		{"order-0003", line("2025-06-30", "2200", benNghe, tanPhong, ""),
			Priced{Lane: pricing.SAME_PROVINCE, Vehicle: motorbike, ChargeableG: 2200, Base: 34000, Surcharge: 1020, Total: 35000, TransitDays: 1}},
		{"order-0005", line("2025-06-30", "1000", hangBac, benNghe, ""),
			Priced{Lane: pricing.CROSS_REGION, Vehicle: truck, ChargeableG: 1000, Base: 38000, Surcharge: 1140, Total: 39000, TransitDays: 3}},
		{"order-0006: volume weight", line("2025-06-30", "800", benNghe, benThanh, `, "length_cm": 30, "width_cm": 20, "height_cm": 20`),
			Priced{Lane: pricing.LOCAL, Vehicle: motorbike, ChargeableG: 2400, Base: 24000, Surcharge: 720, Total: 25000, TransitDays: 0}},
		{"order-0015's price: a ward outside the mapping is fine before the merger", line("2025-06-30", "25000", phuCuong, laiThieu, ""),
			Priced{Lane: pricing.SAME_PROVINCE, Vehicle: motorbike, ChargeableG: 25000, Base: 214000, Surcharge: 6420, Total: 220000, TransitDays: 1}},
		{"no ward at all before the merger", line("2025-06-30", "800", `{"district": "Quận 1", "province": "Hồ Chí Minh"}`, benThanh, ""),
			Priced{Lane: pricing.LOCAL, Vehicle: motorbike, ChargeableG: 800, Base: 15000, Surcharge: 450, Total: 15000, TransitDays: 0}},
	}
	for _, c := range cases {
		wantPriced(t, e, c.why, c.line, c.want)
	}
}

// ---- 3.2 addresses after the merger ----------------------------------------

func TestPricingAfterTheMerger(t *testing.T) {
	e := newEngine(t, exampleData)
	sameProvince1500 := Priced{Lane: pricing.SAME_PROVINCE, Vehicle: motorbike, ChargeableG: 1500, Base: 26000, Surcharge: 0, Total: 26000, TransitDays: 1}
	cases := []struct {
		why  string
		line string
		want Priced
	}{
		{"order-0007: old addresses are converted", line("2025-07-07", "1500", phuCuong, benNghe, ""), sameProvince1500},
		{"order-0008: new addresses", line("2025-07-07", "1500", thuDauMot, saiGon, ""), sameProvince1500},
		{"one order mixing both formats", line("2025-07-07", "1500", thuDauMot, benNghe, ""), sameProvince1500},
		{"the other mix", line("2025-07-07", "1500", phuCuong, saiGon, ""), sameProvince1500},
		{"prefixes on new names", line("2025-07-07", "1500", nw("Phường Thủ Dầu Một", "TP. Hồ Chí Minh"), nw("P. Sài Gòn", "thành phố hồ chí minh"), ""), sameProvince1500},
		{"order-0009: same district, two new wards", line("2025-07-07", "800", benNghe, benThanh, ""),
			Priced{Lane: pricing.SAME_PROVINCE, Vehicle: motorbike, ChargeableG: 800, Base: 22000, Surcharge: 0, Total: 22000, TransitDays: 1}},
		{"order-0010: two old wards, one new ward", line("2025-07-07", "800", tanPhong, tanQuy, ""),
			Priced{Lane: pricing.LOCAL, Vehicle: motorbike, ChargeableG: 800, Base: 15000, Surcharge: 0, Total: 15000, TransitDays: 0}},
		{"order-0014: on the merger date", line("2025-07-01", "25000", phuCuong, benNghe, ""),
			Priced{Lane: pricing.SAME_PROVINCE, Vehicle: motorbike, ChargeableG: 25000, Base: 214000, Surcharge: 6420, Total: 220000, TransitDays: 1}},
	}
	for _, c := range cases {
		wantPriced(t, e, c.why, c.line, c.want)
	}
}

func TestMappingChecks(t *testing.T) {
	e := newEngine(t, exampleData)
	cases := []struct{ why, line, reason string }{
		{"merger day: a ward outside the mapping", line("2025-07-01", "1500", laiThieu, benNghe, ""), UNKNOWN_WARD},
		{"the day after", line("2025-07-02", "1500", benNghe, laiThieu, ""), UNKNOWN_WARD},
		{"old format without a ward", line("2025-07-07", "1500", `{"district": "Quận 1", "province": "Hồ Chí Minh"}`, benNghe, ""), UNKNOWN_WARD},
		{"old format with the wrong district", line("2025-07-07", "1500", old("Bến Nghé", "Quận 7", "Hồ Chí Minh"), benNghe, ""), UNKNOWN_WARD},
		{"new format with an old ward name", line("2025-07-07", "1500", nw("Bến Nghé", "Hồ Chí Minh"), benNghe, ""), UNKNOWN_NEW_ADDRESS},
		{"new format in a retired province (I-08)", line("2025-07-07", "1500", nw("Phú Cường", "Bình Dương"), benNghe, ""), UNKNOWN_NEW_ADDRESS},
		{"new format without a ward", line("2025-07-07", "1500", `{"province": "Hồ Chí Minh"}`, benNghe, ""), UNKNOWN_NEW_ADDRESS},
		{"new ward in the wrong province", line("2025-07-07", "1500", nw("Sài Gòn", "Đồng Nai"), benNghe, ""), UNKNOWN_NEW_ADDRESS},
		{"from is checked before to (new, old)", line("2025-07-07", "1500", nw("Bến Nghé", "Hồ Chí Minh"), laiThieu, ""), UNKNOWN_NEW_ADDRESS},
		{"from is checked before to (old, new)", line("2025-07-07", "1500", laiThieu, nw("Bến Nghé", "Hồ Chí Minh"), ""), UNKNOWN_WARD},
		{"to alone", line("2025-07-07", "1500", benNghe, nw("Bến Nghé", "Hồ Chí Minh"), ""), UNKNOWN_NEW_ADDRESS},
	}
	for _, c := range cases {
		wantReason(t, e, c.why, c.line, c.reason)
	}
}

// ---- 3.3 / 3.4 distance ----------------------------------------------------

func TestDistanceRule(t *testing.T) {
	e := newEngine(t, exampleData)
	cases := []struct {
		why  string
		line string
		want Priced
	}{
		{"order-0018: 35 km is still motorbike", line("2025-09-08", "1500", tranBien, saiGon, ""),
			Priced{Lane: pricing.SAME_REGION, Vehicle: motorbike, ChargeableG: 1500, Base: 35000, Surcharge: 1050, Total: 36000, HasDistance: true, DistanceKm: 35, TransitDays: 2}},
		{"order-0018 on the roads date", line("2025-09-01", "1500", tranBien, saiGon, ""),
			Priced{Lane: pricing.SAME_REGION, Vehicle: motorbike, ChargeableG: 1500, Base: 35000, Surcharge: 1050, Total: 36000, HasDistance: true, DistanceKm: 35, TransitDays: 2}},
		{"order-0018 dated 08-31: lane vehicle, no distance", line("2025-08-31", "1500", tranBien, saiGon, ""),
			Priced{Lane: pricing.SAME_REGION, Vehicle: truck, ChargeableG: 1500, Base: 35000, Surcharge: 2100, Total: 37000, HasDistance: noDistance, TransitDays: 2}},
		{"order-0019: depot Quảng Nam, 70 km, truck", line("2025-09-08", "2200", hoiAn, haiChau, ""),
			Priced{Lane: pricing.SAME_PROVINCE, Vehicle: truck, ChargeableG: 2200, Base: 34000, Surcharge: 2040, Total: 36000, HasDistance: true, DistanceKm: 70, TransitDays: 1}},
		{"order-0020: 110 km, not the direct 120", line("2025-09-08", "1000", binhPhuoc, tranBien, ""),
			Priced{Lane: pricing.SAME_PROVINCE, Vehicle: truck, ChargeableG: 1000, Base: 22000, Surcharge: 1320, Total: 23000, HasDistance: true, DistanceKm: 110, TransitDays: 1}},
		{"order-0021: 1,630 km, 3 extra days", line("2025-09-08", "1000", hoanKiem, saiGon, ""),
			Priced{Lane: pricing.CROSS_REGION, Vehicle: truck, ChargeableG: 1000, Base: 38000, Surcharge: 2280, Total: 40000, HasDistance: true, DistanceKm: 1630, TransitDays: 6}},
		{"same depot without roads is 0 km", line("2025-09-08", "1000", phuQuoc, phuQuoc, ""),
			Priced{Lane: pricing.LOCAL, Vehicle: motorbike, ChargeableG: 1000, Base: 15000, Surcharge: 450, Total: 15000, HasDistance: true, DistanceKm: 0, TransitDays: 0}},
		{"old format: depot is its province (Bình Dương – Hồ Chí Minh 30 km)", line("2025-09-08", "1500", phuCuong, benNghe, ""),
			Priced{Lane: pricing.SAME_PROVINCE, Vehicle: motorbike, ChargeableG: 1500, Base: 26000, Surcharge: 780, Total: 27000, HasDistance: true, DistanceKm: 30, TransitDays: 1}},
		{"new format of the same place: the same quote", line("2025-09-08", "1500", thuDauMot, saiGon, ""),
			Priced{Lane: pricing.SAME_PROVINCE, Vehicle: motorbike, ChargeableG: 1500, Base: 26000, Surcharge: 780, Total: 27000, HasDistance: true, DistanceKm: 30, TransitDays: 1}},
	}
	for _, c := range cases {
		wantPriced(t, e, c.why, c.line, c.want)
	}
}

func TestNoRouteComesAfterTheOtherChecks(t *testing.T) {
	e := newEngine(t, exampleData)
	cases := []struct{ why, line, reason string }{
		{"order-0022: depot Kiên Giang has no road", line("2025-09-08", "1000", phuQuoc, saiGon, ""), NO_ROUTE},
		{"to has no road", line("2025-09-08", "1000", saiGon, phuQuoc, ""), NO_ROUTE},
		{"mapping check first", line("2025-09-08", "1000", phuQuoc, nw("Bến Nghé", "Hồ Chí Minh"), ""), UNKNOWN_NEW_ADDRESS},
		{"input check first", line("2025-09-08", "0", phuQuoc, saiGon, ""), BAD_WEIGHT},
	}
	for _, c := range cases {
		wantReason(t, e, c.why, c.line, c.reason)
	}
	if _, reason := price(t, e, line("2025-08-31", "1000", phuQuoc, saiGon, "")); reason != "" {
		t.Errorf("before the distance rule there is no NO_ROUTE, got %s", reason)
	}
}

// writeRoads copies the example data with another roads.json.
func writeRoads(t *testing.T, roads string) string {
	t.Helper()
	dir := t.TempDir()
	entries, err := os.ReadDir(exampleData)
	if err != nil {
		t.Fatal(err)
	}
	for _, en := range entries {
		raw, err := os.ReadFile(filepath.Join(exampleData, en.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, en.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "roads.json"), []byte(roads), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRoadsBeforeTheMerger(t *testing.T) {
	// I-14 / T-02: the judges' data may start the distance rule first. Here it
	// starts on 06-26; an order dated 06-30 is not converted, its depot is its
	// province, and it still needs a district.
	ninhBinh := old("Ninh Khánh", "Hoa Lư", "Ninh Bình")
	roads := func(km int) string {
		return fmt.Sprintf(`{"effective_from": "2025-06-26", "motorbike_max_km": 499, "extra_day_km": 500,
			"roads": [{"from": "Hà Nội", "to": "Ninh Bình", "km": %d}]}`, km)
	}
	cases := []struct {
		km   int
		want Priced
	}{
		// SAME_REGION base 30,000. Petrol 21,507 and diesel 19,707: one step, 3% = 900.
		{499, Priced{Lane: pricing.SAME_REGION, Vehicle: motorbike, ChargeableG: 1000, Base: 30000, Surcharge: 900, Total: 31000, HasDistance: true, DistanceKm: 499, TransitDays: 2}},
		{500, Priced{Lane: pricing.SAME_REGION, Vehicle: truck, ChargeableG: 1000, Base: 30000, Surcharge: 900, Total: 31000, HasDistance: true, DistanceKm: 500, TransitDays: 3}},
		{999, Priced{Lane: pricing.SAME_REGION, Vehicle: truck, ChargeableG: 1000, Base: 30000, Surcharge: 900, Total: 31000, HasDistance: true, DistanceKm: 999, TransitDays: 3}},
		{1000, Priced{Lane: pricing.SAME_REGION, Vehicle: truck, ChargeableG: 1000, Base: 30000, Surcharge: 900, Total: 31000, HasDistance: true, DistanceKm: 1000, TransitDays: 4}},
	}
	for _, c := range cases {
		e := newEngine(t, writeRoads(t, roads(c.km)))
		wantPriced(t, e, fmt.Sprintf("%d km", c.km), line("2025-06-30", "1000", hangBac, ninhBinh, ""), c.want)
		wantReason(t, e, "still needs a district", line("2025-06-30", "1000", nw("Hoàn Kiếm", "Hà Nội"), ninhBinh, ""), MISSING_DISTRICT)
	}
}

func TestEngineNeedsTheDistanceRuleVehicles(t *testing.T) {
	data, err := dataset.Load(exampleData)
	if err != nil {
		t.Fatal(err)
	}
	delete(data.Fees.Fuel, "motorbike")
	if _, err := New(data); err == nil {
		t.Fatal("the distance rule needs a motorbike fuel setting")
	}
}
