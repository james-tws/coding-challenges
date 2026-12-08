package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mergerday/internal/date"
	"mergerday/internal/order"
	"mergerday/internal/quote"
)

// ---- helpers ---------------------------------------------------------------

// withID gives a line built by line() its own order_id.
func withID(id, l string) string {
	return strings.Replace(l, `"order_id": "t"`, `"order_id": "`+id+`"`, 1)
}

func quoteOf(t *testing.T, e *Engine, id, l string) quote.Quote {
	t.Helper()
	o, err := order.Parse([]byte(withID(id, l)))
	if err != nil {
		t.Fatalf("%s: %v", l, err)
	}
	q, err := e.Quote(o)
	if err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	return q
}

func day(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// wantDates checks a quoted order's pickup and promised dates.
func wantDates(t *testing.T, q quote.Quote, pickup, promised string) {
	t.Helper()
	if q.Reason != "" {
		t.Errorf("%s: rejected with %s, want pickup %s", q.OrderID, q.Reason, pickup)
		return
	}
	if q.Pickup.String() != pickup || q.Promised.String() != promised {
		t.Errorf("%s: pickup %s promised %s; want %s, %s", q.OrderID, q.Pickup, q.Promised, pickup, promised)
	}
}

func wantRejected(t *testing.T, q quote.Quote, reason string) {
	t.Helper()
	if q.Reason != reason {
		t.Errorf("%s: reason %q (pickup %s), want %q", q.OrderID, q.Reason, q.Pickup, reason)
	}
}

// Addresses used below: two Hồ Chí Minh wards (SAME_PROVINCE before and after
// the merger, motorbike, hub Hồ Chí Minh) and two Bình Dương wards.
var (
	q1 = benNghe
	q7 = tanPhong
)

// ---- 4.1 hub and TOO_HEAVY -------------------------------------------------

func TestTooHeavyUsesTheHubOfTheOrderDate(t *testing.T) {
	e := newEngine(t, exampleData)
	// order-0015: 25 kg from Bình Dương (20 kg/day) on 06-30, although the
	// Hồ Chí Minh hub it would slip into has 80 kg.
	wantRejected(t, quoteOf(t, e, "0015", line("2025-06-30", "25000", phuCuong, laiThieu, "")), TOO_HEAVY)
	// Exactly the capacity is fine.
	wantDates(t, quoteOf(t, e, "full", line("2025-06-30", "20000", phuCuong, laiThieu, "")), "2025-06-30", "2025-07-01")
}

func TestTooHeavyUsesTheChargeableWeight(t *testing.T) {
	e := newEngine(t, exampleData)
	// 1 kg, but 50×50×50 / 5 = 25,000 g against Bình Dương's 20 kg (I-10).
	wantRejected(t, quoteOf(t, e, "bulky", line("2025-06-30", "1000", phuCuong, laiThieu, `, "length_cm": 50, "width_cm": 50, "height_cm": 50`)), TOO_HEAVY)
}

func TestTooHeavyIsTheLastCheck(t *testing.T) {
	e := newEngine(t, exampleData)
	wantRejected(t, quoteOf(t, e, "a", line("2025-07-07", "999999", laiThieu, q1, "")), UNKNOWN_WARD)
	wantRejected(t, quoteOf(t, e, "b", line("2025-09-08", "999999", phuQuoc, saiGon, "")), NO_ROUTE)
	wantRejected(t, quoteOf(t, e, "c", line("2025-07-07", "1e400", q1, q7, "")), TOO_HEAVY) // I-02
}

func TestTooHeavyForTrucksAndAfterTheMerger(t *testing.T) {
	e := newEngine(t, exampleData)
	wantRejected(t, quoteOf(t, e, "truck", line("2025-06-30", "100001", phuCuong, q1, "")), TOO_HEAVY) // hub Nam, 100 kg
	wantDates(t, quoteOf(t, e, "truck-full", line("2025-06-30", "100000", phuCuong, q1, "")), "2025-06-30", "2025-07-02")
	wantRejected(t, quoteOf(t, e, "hcm", line("2025-07-01", "80001", phuCuong, q1, "")), TOO_HEAVY) // hub Hồ Chí Minh, 80 kg
	wantDates(t, quoteOf(t, e, "0014", line("2025-07-01", "25000", phuCuong, q1, "")), "2025-07-01", "2025-07-02")
}

// ---- 4.2 pickup day --------------------------------------------------------

func TestAHubFillsUp(t *testing.T) {
	// README 2.3: a hub of 60 kg, three orders of 25 kg on 06-28 (order-0011 to 0013).
	e := newEngine(t, exampleData)
	wantDates(t, quoteOf(t, e, "0011", line("2025-06-28", "25000", q1, q7, "")), "2025-06-28", "2025-06-29")
	wantDates(t, quoteOf(t, e, "0012", line("2025-06-28", "25000", q1, q7, "")), "2025-06-28", "2025-06-29")
	wantDates(t, quoteOf(t, e, "0013", line("2025-06-28", "25000", q1, q7, "")), "2025-06-29", "2025-06-30")
	// 06-28 holds 50 kg: 10 kg still fit, exactly.
	wantDates(t, quoteOf(t, e, "exact", line("2025-06-28", "10000", q1, q7, "")), "2025-06-28", "2025-06-29")
	wantDates(t, quoteOf(t, e, "one-gram", line("2025-06-28", "1", q1, q7, "")), "2025-06-29", "2025-06-30")
}

func TestARejectedOrderTakesNoRoom(t *testing.T) {
	e := newEngine(t, exampleData)
	wantDates(t, quoteOf(t, e, "a", line("2025-06-30", "15000", phuCuong, laiThieu, "")), "2025-06-30", "2025-07-01")
	wantRejected(t, quoteOf(t, e, "b", line("2025-06-30", "25000", phuCuong, laiThieu, "")), TOO_HEAVY)
	wantRejected(t, quoteOf(t, e, "c", line("2025-06-30", "0", phuCuong, laiThieu, "")), BAD_WEIGHT)
	wantDates(t, quoteOf(t, e, "d", line("2025-06-30", "5000", phuCuong, laiThieu, "")), "2025-06-30", "2025-07-01")
}

func TestAnOrderThatSlipsPastTheMergerUsesTheNewHub(t *testing.T) {
	// order-0016 and 0017: Bình Dương holds 20 kg; the second 15 kg slips to
	// 07-01 and takes room in the Hồ Chí Minh hub (80 kg), at the old price.
	e := newEngine(t, exampleData)
	wantDates(t, quoteOf(t, e, "0016", line("2025-06-30", "15000", phuCuong, laiThieu, "")), "2025-06-30", "2025-07-01")
	q := quoteOf(t, e, "0017", line("2025-06-30", "15000", phuCuong, laiThieu, ""))
	wantDates(t, q, "2025-07-01", "2025-07-02")
	if q.Lane != "SAME_PROVINCE" || q.Base != 134000 || q.Surcharge != 4020 || q.Total != 138000 {
		t.Errorf("order-0017 keeps its pre-merger price: %+v", q)
	}
	// Hồ Chí Minh on 07-01 now holds 15 kg: 65 kg fit exactly, then nothing.
	wantDates(t, quoteOf(t, e, "hcm-65", line("2025-07-01", "65000", q1, q7, "")), "2025-07-01", "2025-07-02")
	wantDates(t, quoteOf(t, e, "hcm-1g", line("2025-07-01", "1", q1, q7, "")), "2025-07-02", "2025-07-03")
}

func TestCapacityBoardOfThePickupDay(t *testing.T) {
	// Hồ Chí Minh: 60 kg until 06-30, 80 kg from 07-01.
	e := newEngine(t, exampleData)
	wantDates(t, quoteOf(t, e, "a", line("2025-06-30", "60000", q1, q7, "")), "2025-06-30", "2025-07-01")
	wantDates(t, quoteOf(t, e, "b", line("2025-06-30", "30000", q1, q7, "")), "2025-07-01", "2025-07-02")
	// 30 + 50 = 80 kg fits 07-01 only with the board of 07-01.
	wantDates(t, quoteOf(t, e, "c", line("2025-06-30", "50000", q1, q7, "")), "2025-07-01", "2025-07-02")
}

func TestOrdersArrivingOutOfDateOrder(t *testing.T) {
	e := newEngine(t, exampleData)
	wantDates(t, quoteOf(t, e, "late-date", line("2025-06-30", "60000", q1, q7, "")), "2025-06-30", "2025-07-01")
	wantDates(t, quoteOf(t, e, "early-date", line("2025-06-29", "60000", q1, q7, "")), "2025-06-29", "2025-06-30")
	wantDates(t, quoteOf(t, e, "early-again", line("2025-06-29", "1", q1, q7, "")), "2025-07-01", "2025-07-02")
}

func TestTruckHubsDoNotChange(t *testing.T) {
	e := newEngine(t, exampleData)
	// A Bình Dương truck order slips past the merger and stays in the Nam hub.
	wantDates(t, quoteOf(t, e, "a", line("2025-06-30", "100000", phuCuong, q1, "")), "2025-06-30", "2025-07-02")
	wantDates(t, quoteOf(t, e, "b", line("2025-06-30", "60000", phuCuong, q1, "")), "2025-07-01", "2025-07-03")
	// A Hồ Chí Minh truck order (CROSS_REGION) on 07-01 shares the Nam hub: 60 + 50 > 100.
	wantDates(t, quoteOf(t, e, "c", line("2025-07-01", "50000", q1, hangBac, "")), "2025-07-02", "2025-07-05")
}

func TestOrderDatedBeforeTheDistanceRuleKeepsItsLaneVehicle(t *testing.T) {
	// X-06: dated 08-31, picked up on 09-01 when the rule has started.
	e := newEngine(t, exampleData)
	wantDates(t, quoteOf(t, e, "fill", line("2025-08-31", "100000", tranBien, saiGon, "")), "2025-08-31", "2025-09-02")
	q := quoteOf(t, e, "0018-08-31", line("2025-08-31", "1500", tranBien, saiGon, ""))
	wantDates(t, q, "2025-09-01", "2025-09-03")
	if q.HasDistance || q.Surcharge != 2100 || q.Total != 37000 {
		t.Errorf("truck price and no distance expected, got %+v", q)
	}
}

func TestDistanceRuleVehicleChoosesTheHub(t *testing.T) {
	e := newEngine(t, exampleData)
	// order-0019: SAME_PROVINCE in Đà Nẵng but 70 km: truck, hub Trung (60 kg).
	wantDates(t, quoteOf(t, e, "a", line("2025-09-08", "60000", hoiAn, haiChau, "")), "2025-09-08", "2025-09-09")
	wantDates(t, quoteOf(t, e, "b", line("2025-09-08", "1", hoiAn, haiChau, "")), "2025-09-09", "2025-09-10")
	// order-0018: 35 km, motorbike from the Đồng Nai hub (40 kg), not Nam.
	wantDates(t, quoteOf(t, e, "c", line("2025-09-08", "40000", tranBien, saiGon, "")), "2025-09-08", "2025-09-10")
	wantDates(t, quoteOf(t, e, "d", line("2025-09-08", "1", tranBien, saiGon, "")), "2025-09-09", "2025-09-11")
}

func TestPromisedDate(t *testing.T) {
	e := newEngine(t, exampleData)
	wantDates(t, quoteOf(t, e, "0001", line("2025-06-30", "1500", phuCuong, q1, "")), "2025-06-30", "2025-07-02")
	wantDates(t, quoteOf(t, e, "0002", line("2025-06-30", "800", q1, benThanh, "")), "2025-06-30", "2025-06-30")
	wantDates(t, quoteOf(t, e, "0021", line("2025-09-08", "1000", hoanKiem, saiGon, "")), "2025-09-08", "2025-09-14")
	wantDates(t, quoteOf(t, e, "year-end", line("2025-12-31", "1000", hoanKiem, saiGon, "")), "2025-12-31", "2026-01-06")
}

// ---- 4.4 duplicates --------------------------------------------------------

func TestADuplicateOrder(t *testing.T) {
	e := newEngine(t, exampleData)
	first := quoteOf(t, e, "dup", line("2025-06-28", "25000", q1, q7, ""))
	again := quoteOf(t, e, "dup", line("2025-09-08", "1", saiGon, saiGon, "")) // the rest differs
	if first.Duplicate || !again.Duplicate {
		t.Fatalf("duplicate flags: %v, %v", first.Duplicate, again.Duplicate)
	}
	again.Duplicate = false
	if again != first {
		t.Errorf("a duplicate repeats the first line:\n first %+v\n again %+v", first, again)
	}
	// The duplicate took no room: 06-28 still holds 25 kg, so 35 kg fit.
	wantDates(t, quoteOf(t, e, "next", line("2025-06-28", "35000", q1, q7, "")), "2025-06-28", "2025-06-29")
}

func TestADuplicateOfARejectedOrder(t *testing.T) {
	e := newEngine(t, exampleData)
	first := quoteOf(t, e, "0004", line("2025-06-20", "1500", phuCuong, q1, ""))
	again := quoteOf(t, e, "0004", line("2025-06-30", "1500", phuCuong, q1, ""))
	if first.Reason != NO_PRICE_BOARD || again.Reason != NO_PRICE_BOARD || !again.Duplicate {
		t.Errorf("first %+v, again %+v", first, again)
	}
	// The second line would have been quoted; it took no room either.
	wantDates(t, quoteOf(t, e, "truck", line("2025-06-30", "100000", phuCuong, q1, "")), "2025-06-30", "2025-07-02")
}

func TestDuplicateKeyIsTheExactOrderID(t *testing.T) {
	e := newEngine(t, exampleData)
	quoteOf(t, e, "Order-1", line("2025-06-30", "1500", phuCuong, q1, ""))
	for _, id := range []string{"order-1", "Order-1 ", "Order-1\u00a0"} {
		if q := quoteOf(t, e, id, line("2025-06-30", "1500", phuCuong, q1, "")); q.Duplicate {
			t.Errorf("%q is another order", id)
		}
	}
}

// ---- 4.5 backward compatibility (AC-07) ------------------------------------

// withoutMapping copies the example data with a mapping.csv that has no rows.
func withoutMapping(t *testing.T) string {
	t.Helper()
	dir := writeRoads(t, mustRead(t, filepath.Join(exampleData, "roads.json")))
	if err := os.WriteFile(filepath.Join(dir, "mapping.csv"), []byte("old_province,old_district,old_ward,new_province,new_ward,effective_from\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// BC-01: an order dated before the merger keeps its addresses, lane, base fee,
// surcharge, total, vehicle and transit days exactly as if there were no mapping.
func TestBC01OldOrdersKeepTheirPrice(t *testing.T) {
	orders := []string{
		line("2025-06-30", "1500", phuCuong, q1, ""), // order-0001
		line("2025-06-30", "800", q1, benThanh, ""),  // order-0002
		line("2025-06-30", "2200", q1, q7, ""),       // order-0003
		line("2025-06-30", "1000", hangBac, q1, ""),  // order-0005
		line("2025-06-30", "800", q1, benThanh, `, "length_cm": 30, "width_cm": 20, "height_cm": 20`),
		line("2025-06-30", "15000", phuCuong, laiThieu, ""), // a ward the mapping does not know
		line("2025-06-26", "1000", old("Minh An", "Hội An", "Quảng Nam"), old("Thạch Thang", "Hải Châu", "Đà Nẵng"), ""),
		line("2025-06-30", "3000", old("Tân Phú", "Đồng Xoài", "Bình Phước"), old("Quang Vinh", "Biên Hòa", "Đồng Nai"), ""),
	}
	withMapping := newEngine(t, exampleData)
	noMapping := newEngine(t, withoutMapping(t))
	for i, l := range orders {
		id := string(rune('a' + i))
		a, b := quoteOf(t, withMapping, id, l), quoteOf(t, noMapping, id, l)
		if a != b {
			t.Errorf("order %s differs:\n with mapping    %+v\n without mapping %+v", id, a, b)
		}
		pa, ra := price(t, withMapping, l)
		pb, rb := price(t, noMapping, l)
		if pa != pb || ra != rb {
			t.Errorf("order %s: price differs: %+v / %+v", id, pa, pb)
		}
	}
}

// BC-01, second rule: only dispatch looks ahead. An old order that slips past
// the merger keeps its price and gets the hub of the pickup day.
func TestBC01ASlippingOrderChangesOnlyItsHubAndDates(t *testing.T) {
	l := line("2025-06-30", "15000", phuCuong, laiThieu, "")
	withMapping := newEngine(t, exampleData)
	noMapping := newEngine(t, withoutMapping(t))
	pa, _ := price(t, withMapping, l)
	pb, _ := price(t, noMapping, l)
	if pa != pb {
		t.Fatalf("price differs: %+v / %+v", pa, pb)
	}
	quoteOf(t, withMapping, "0016", l)
	slipped := quoteOf(t, withMapping, "0017", l)
	wantDates(t, slipped, "2025-07-01", "2025-07-02")
	if slipped.Lane != pa.Lane || slipped.ChargeableG != pa.ChargeableG || slipped.Base != pa.Base || slipped.Surcharge != pa.Surcharge || slipped.Total != pa.Total || slipped.HasDistance {
		t.Errorf("slipped order changed its price: %+v vs %+v", slipped, pa)
	}
}

// BC-02: after the merger, the old and the new address of a place give the same
// quote apart from order_id, in two runs that start from the same state.
func TestBC02OldAndNewAddressesGiveTheSameQuote(t *testing.T) {
	state := []string{ // orders already in both runs: the Hồ Chí Minh hub on 07-07 holds 70 kg
		line("2025-07-07", "40000", saiGon, q7, ""),
		line("2025-07-07", "30000", thuDauMot, benThanh, ""),
	}
	cases := []struct{ why, oldLine, newLine string }{
		{"order-0007 / 0008", line("2025-07-07", "1500", phuCuong, q1, ""), line("2025-07-07", "1500", thuDauMot, saiGon, "")},
		{"slips because of the state", line("2025-07-07", "15000", phuCuong, q1, ""), line("2025-07-07", "15000", thuDauMot, saiGon, "")},
		{"two old wards, one new ward: LOCAL", line("2025-07-07", "800", q7, tanQuy, ""), line("2025-07-07", "800", nw("Tân Hưng", "Hồ Chí Minh"), nw("Tân Hưng", "Hồ Chí Minh"), "")},
		{"distance rule, depot Bình Dương", line("2025-09-08", "1500", phuCuong, q1, ""), line("2025-09-08", "1500", thuDauMot, saiGon, "")},
		{"distance rule, depot Quảng Nam", line("2025-09-08", "2200", old("Minh An", "Hội An", "Quảng Nam"), old("Thạch Thang", "Hải Châu", "Đà Nẵng"), ""), line("2025-09-08", "2200", hoiAn, haiChau, "")},
		{"distance rule, depot Bình Phước", line("2025-09-08", "1000", old("Tân Phú", "Đồng Xoài", "Bình Phước"), old("Quang Vinh", "Biên Hòa", "Đồng Nai"), ""), line("2025-09-08", "1000", binhPhuoc, tranBien, "")},
		{"no route either way", line("2025-09-08", "1000", old("Dương Đông", "Phú Quốc", "Kiên Giang"), q1, ""), line("2025-09-08", "1000", phuQuoc, saiGon, "")},
	}
	for _, c := range cases {
		run := func(l string) quote.Quote {
			e := newEngine(t, exampleData)
			for i, s := range state {
				quoteOf(t, e, "state-"+string(rune('a'+i)), s)
			}
			return quoteOf(t, e, "x", l)
		}
		a, b := run(c.oldLine), run(c.newLine)
		if a != b {
			t.Errorf("%s:\n old address %+v\n new address %+v", c.why, a, b)
		}
	}
}
