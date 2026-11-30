package quote

import (
	"encoding/json"
	"testing"

	"mergerday/internal/date"
)

func day(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// The two lines below are copied from README 2.7 (joined onto one line).
const briefQuoted = `{"order_id": "order-0001", "status": "quoted", "lane": "SAME_REGION", "chargeable_g": 1500, "base": 35000, "surcharge": 1050, "total": 36000, "distance_km": null, "pickup_date": "2025-06-30", "promised_date": "2025-07-02", "duplicate": false, "reason": null}`
const briefRejected = `{"order_id": "order-0004", "status": "rejected", "lane": null, "chargeable_g": null, "base": null, "surcharge": null, "total": null, "distance_km": null, "pickup_date": null, "promised_date": null, "duplicate": false, "reason": "NO_PRICE_BOARD"}`

func TestQuotedLineIsTheBriefsLine(t *testing.T) {
	q := Quote{OrderID: "order-0001", Lane: "SAME_REGION", ChargeableG: 1500, Base: 35000, Surcharge: 1050, Total: 36000,
		Pickup: day(t, "2025-06-30"), Promised: day(t, "2025-07-02")}
	if got := string(q.AppendJSON(nil)); got != briefQuoted {
		t.Fatalf("got\n%s\nwant\n%s", got, briefQuoted)
	}
}

func TestRejectedLineIsTheBriefsLine(t *testing.T) {
	if got := string(Rejected("order-0004", "NO_PRICE_BOARD").AppendJSON(nil)); got != briefRejected {
		t.Fatalf("got\n%s\nwant\n%s", got, briefRejected)
	}
}

func TestDistanceAndDuplicate(t *testing.T) {
	q := Quote{OrderID: "order-0021", Lane: "CROSS_REGION", ChargeableG: 1000, Base: 38000, Surcharge: 2280, Total: 40000,
		HasDistance: true, DistanceKm: 1630, Pickup: day(t, "2025-09-08"), Promised: day(t, "2025-09-14"), Duplicate: true}
	want := `{"order_id": "order-0021", "status": "quoted", "lane": "CROSS_REGION", "chargeable_g": 1000, "base": 38000, "surcharge": 2280, "total": 40000, "distance_km": 1630, "pickup_date": "2025-09-08", "promised_date": "2025-09-14", "duplicate": true, "reason": null}`
	if got := string(q.AppendJSON(nil)); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	zero := Quote{OrderID: "z", Lane: "LOCAL", HasDistance: true, DistanceKm: 0, Pickup: day(t, "2025-09-08"), Promised: day(t, "2025-09-08")}
	var parsed map[string]any
	if err := json.Unmarshal(zero.AppendJSON(nil), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed["distance_km"] != float64(0) {
		t.Errorf("same depot must print 0, got %v", parsed["distance_km"])
	}
}

func TestRejectedDuplicateKeepsItsReason(t *testing.T) {
	q := Rejected("order-0004", "NO_PRICE_BOARD")
	q.Duplicate = true
	var parsed map[string]any
	if err := json.Unmarshal(q.AppendJSON(nil), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed["duplicate"] != true || parsed["reason"] != "NO_PRICE_BOARD" || parsed["status"] != "rejected" {
		t.Errorf("got %v", parsed)
	}
}

func TestOrderIDRoundTripsThroughJSON(t *testing.T) {
	for _, id := range []string{`a "quoted" id`, `back\slash`, `<b>&amp;</b>`, "tab\there", "line\nbreak", "\x00\x1f", `Đơn hàng 1`, " ", ``} {
		var parsed map[string]any
		line := Rejected(id, "BAD_WEIGHT").AppendJSON(nil)
		if err := json.Unmarshal(line, &parsed); err != nil {
			t.Fatalf("%q: %v in %s", id, err, line)
		}
		if parsed["order_id"] != id {
			t.Errorf("got %q, want %q", parsed["order_id"], id)
		}
	}
}

func TestLargeNumbersStayIntegers(t *testing.T) {
	q := Quote{OrderID: "big", Lane: "LOCAL", ChargeableG: 9223372036854775807, Base: 1, Surcharge: 0, Total: 0,
		Pickup: day(t, "2025-09-08"), Promised: day(t, "2025-09-08")}
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(q.AppendJSON(nil), &parsed); err != nil {
		t.Fatal(err)
	}
	if got := string(parsed["chargeable_g"]); got != "9223372036854775807" {
		t.Errorf("got %s", got)
	}
}
