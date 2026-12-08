package check

import (
	"strings"
	"testing"

	"mergerday/internal/dataset"
)

func loadData(t *testing.T) *dataset.Data {
	t.Helper()
	d, err := dataset.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Lines from the brief's worked examples (order-0001, order-0004, order-0018),
// written out by hand.
const (
	in1  = `{"order_id": "o1", "created_at": "2025-06-30", "weight_g": 1500, "from": {"ward": "Phú Cường", "district": "Thủ Dầu Một", "province": "Bình Dương"}, "to": {"ward": "Bến Nghé", "district": "Quận 1", "province": "Hồ Chí Minh"}}`
	out1 = `{"order_id": "o1", "status": "quoted", "lane": "SAME_REGION", "chargeable_g": 1500, "base": 35000, "surcharge": 1050, "total": 36000, "distance_km": null, "pickup_date": "2025-06-30", "promised_date": "2025-07-02", "duplicate": false, "reason": null}`
	dup1 = `{"order_id": "o1", "status": "quoted", "lane": "SAME_REGION", "chargeable_g": 1500, "base": 35000, "surcharge": 1050, "total": 36000, "distance_km": null, "pickup_date": "2025-06-30", "promised_date": "2025-07-02", "duplicate": true, "reason": null}`
	in2  = `{"order_id": "o2", "created_at": "2025-06-25", "weight_g": 1500, "from": {"ward": "Phú Cường", "district": "Thủ Dầu Một", "province": "Bình Dương"}, "to": {"ward": "Bến Nghé", "district": "Quận 1", "province": "Hồ Chí Minh"}}`
	out2 = `{"order_id": "o2", "status": "rejected", "lane": null, "chargeable_g": null, "base": null, "surcharge": null, "total": null, "distance_km": null, "pickup_date": null, "promised_date": null, "duplicate": false, "reason": "NO_PRICE_BOARD"}`
	in3  = `{"order_id": "o3", "created_at": "2025-09-08", "weight_g": 1500, "from": {"ward": "Trấn Biên", "province": "Đồng Nai"}, "to": {"ward": "Sài Gòn", "province": "Hồ Chí Minh"}}`
	out3 = `{"order_id": "o3", "status": "quoted", "lane": "SAME_REGION", "chargeable_g": 1500, "base": 35000, "surcharge": 1050, "total": 36000, "distance_km": 35, "pickup_date": "2025-09-08", "promised_date": "2025-09-10", "duplicate": false, "reason": null}`
)

func runCheck(t *testing.T, orders, quotes []string) Report {
	t.Helper()
	r, err := Run(loadData(t), strings.NewReader(strings.Join(orders, "\n")+"\n"), strings.NewReader(strings.Join(quotes, "\n")+"\n"))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func wantClean(t *testing.T, r Report) {
	t.Helper()
	if len(r.Violations) != 0 {
		t.Fatalf("want no violations, got %q", r.Violations)
	}
}

func wantViolation(t *testing.T, r Report, part string) {
	t.Helper()
	for _, v := range r.Violations {
		if strings.Contains(v, part) {
			return
		}
	}
	t.Fatalf("want a violation containing %q, got %q", part, r.Violations)
}

func TestACorrectRunIsClean(t *testing.T) {
	r := runCheck(t, []string{in1, in2, in3, in1}, []string{out1, out2, out3, dup1})
	wantClean(t, r)
	if r.Lines != 4 || r.Quoted != 2 || r.Rejected != 1 || r.Duplicates != 1 {
		t.Fatalf("counts %+v", r)
	}
}

func TestLineCountAndOrderID(t *testing.T) {
	wantViolation(t, runCheck(t, []string{in1, in2}, []string{out1}), "1 output lines for 2 orders")
	wantViolation(t, runCheck(t, []string{in2}, []string{out1}), `line 1: order_id "o1", order has "o2"`)
}

func TestDuplicates(t *testing.T) {
	// A first occurrence marked duplicate, and a repeat not marked.
	wantViolation(t, runCheck(t, []string{in1}, []string{dup1}), "line 1: duplicate true on the first o1")
	wantViolation(t, runCheck(t, []string{in1, in1}, []string{out1, out1}), "line 2: duplicate false on a repeat of o1")
	// A repeat that differs from the first line in another field.
	changed := strings.Replace(dup1, `"total": 36000`, `"total": 37000`, 1)
	wantViolation(t, runCheck(t, []string{in1, in1}, []string{out1, changed}), "line 2: differs from line 1")
}

func TestQuoteShape(t *testing.T) {
	cases := map[string]string{
		"key order":             strings.Replace(out1, `"lane": "SAME_REGION", "chargeable_g": 1500`, `"chargeable_g": 1500, "lane": "SAME_REGION"`, 1),
		"not a whole number":    strings.Replace(out1, `"total": 36000`, `"total": 36000.0`, 1),
		"unknown lane":          strings.Replace(out1, `"SAME_REGION"`, `"SAME_AREA"`, 1),
		"reason on a quote":     strings.Replace(out1, `"reason": null`, `"reason": "TOO_HEAVY"`, 1),
		"total not base":        strings.Replace(out1, `"total": 36000`, `"total": 35000`, 1),
		"surcharge over cap":    strings.Replace(strings.Replace(out1, `"surcharge": 1050`, `"surcharge": 5300`, 1), `"total": 36000`, `"total": 40000`, 1),
		"chargeable below":      strings.Replace(out1, `"chargeable_g": 1500`, `"chargeable_g": 1400`, 1),
		"pickup before order":   strings.Replace(out1, `"pickup_date": "2025-06-30"`, `"pickup_date": "2025-06-29"`, 1),
		"promised not transit":  strings.Replace(out1, `"promised_date": "2025-07-02"`, `"promised_date": "2025-07-03"`, 1),
		"distance before roads": strings.Replace(out1, `"distance_km": null`, `"distance_km": 30`, 1),
	}
	want := map[string]string{
		"key order":             "key order",
		"not a whole number":    "total is not a whole number",
		"unknown lane":          `unknown lane "SAME_AREA"`,
		"reason on a quote":     "quoted with a reason",
		"total not base":        "total 35000 is not base 35000 + surcharge 1050 rounded half up",
		"surcharge over cap":    "surcharge 5300 above the cap",
		"chargeable below":      "chargeable 1400 below the weight 1500",
		"pickup before order":   "pickup 2025-06-29 before the order date 2025-06-30",
		"promised not transit":  "promised 2025-07-03, want 2025-07-02",
		"distance before roads": "distance before the roads date",
	}
	for name, line := range cases {
		t.Run(name, func(t *testing.T) {
			wantViolation(t, runCheck(t, []string{in1}, []string{line}), want[name])
		})
	}
}

func TestRejectedShape(t *testing.T) {
	wantViolation(t, runCheck(t, []string{in2}, []string{strings.Replace(out2, `"base": null`, `"base": 0`, 1)}), "rejected with base")
	wantViolation(t, runCheck(t, []string{in2}, []string{strings.Replace(out2, `"NO_PRICE_BOARD"`, `"TOO_LATE"`, 1)}), `unknown reason "TOO_LATE"`)
}

func TestDistanceAndExtraDays(t *testing.T) {
	// After the roads date a quote needs a distance; promised adds the extra days.
	wantViolation(t, runCheck(t, []string{in3}, []string{strings.Replace(out3, `"distance_km": 35`, `"distance_km": null`, 1)}), "no distance on or after the roads date")
	far := strings.Replace(strings.Replace(out3, `"distance_km": 35`, `"distance_km": 1000`, 1), `"promised_date": "2025-09-10"`, `"promised_date": "2025-09-12"`, 1)
	wantClean(t, runCheck(t, []string{in3}, []string{far})) // 2 transit + 1000/500 = 4 days
	wantViolation(t, runCheck(t, []string{in3}, []string{strings.Replace(far, "2025-09-12", "2025-09-10", 1)}), "promised 2025-09-10, want 2025-09-12")
}

// The booked weight per hub and day never passes the capacity of that day's
// board. o1-style orders go by truck from Nam (100 kg); o3 by motorbike from
// Đồng Nai (40 kg). Hubs are worked out by the checker, not read from the engine.
func TestHubCapacity(t *testing.T) {
	heavy := func(id string, g, day string) (string, string) {
		in := strings.Replace(strings.Replace(in1, `"o1"`, `"`+id+`"`, 1), `"weight_g": 1500`, `"weight_g": `+g, 1)
		out := strings.Replace(out1, `"o1"`, `"`+id+`"`, 1)
		out = strings.Replace(out, `"chargeable_g": 1500`, `"chargeable_g": `+g, 1)
		out = strings.Replace(out, `"pickup_date": "2025-06-30"`, `"pickup_date": "`+day+`"`, 1)
		return in, out
	}
	// The checker does not re-price (that is the oracle's job), so these lines
	// keep order-0001's base and total with other weights.
	a, aOut := heavy("a", "60000", "2025-06-30")
	b, bOut := heavy("b", "40000", "2025-06-30")
	c, cOut := heavy("c", "1000", "2025-06-30")
	r := runCheck(t, []string{a, b}, []string{aOut, bOut})
	for _, v := range r.Violations {
		if strings.Contains(v, "booked") {
			t.Fatalf("100 kg exactly must fit: %q", v)
		}
	}
	r = runCheck(t, []string{a, b, c}, []string{aOut, bOut, cOut})
	wantViolation(t, r, "truck hub nam on 2025-06-30: booked 101000 g, capacity 100000 g")
	if r.Hubs == 0 {
		t.Fatal("no hub days counted")
	}
}

// A motorbike order dated before the merger that is picked up on or after it
// counts against its new province's hub (README 2.4.6).
func TestSlippedOrderCountsInTheNewHub(t *testing.T) {
	mk := func(id, g, pickup string) (string, string) {
		in := `{"order_id": "` + id + `", "created_at": "2025-06-30", "weight_g": ` + g + `, "from": {"ward": "Phú Cường", "district": "Thủ Dầu Một", "province": "Bình Dương"}, "to": {"ward": "Chánh Nghĩa", "district": "Dĩ An", "province": "Bình Dương"}}`
		out := `{"order_id": "` + id + `", "status": "quoted", "lane": "SAME_PROVINCE", "chargeable_g": ` + g + `, "base": 22000, "surcharge": 660, "total": 23000, "distance_km": null, "pickup_date": "` + pickup + `", "promised_date": "2025-07-02", "duplicate": false, "reason": null}`
		return in, out
	}
	// 80 kg of HCM on 07-01 taken by HCM orders, then a BD order slips in: over.
	hcmIn := `{"order_id": "h", "created_at": "2025-07-01", "weight_g": 80000, "from": {"ward": "Bến Nghé", "district": "Quận 1", "province": "Hồ Chí Minh"}, "to": {"ward": "Bến Thành", "district": "Quận 1", "province": "Hồ Chí Minh"}}`
	hcmOut := `{"order_id": "h", "status": "quoted", "lane": "SAME_PROVINCE", "chargeable_g": 80000, "base": 22000, "surcharge": 660, "total": 23000, "distance_km": null, "pickup_date": "2025-07-01", "promised_date": "2025-07-02", "duplicate": false, "reason": null}`
	bd, bdOut := mk("s", "1000", "2025-07-01")
	r := runCheck(t, []string{hcmIn, bd}, []string{hcmOut, bdOut})
	wantViolation(t, r, "motorbike hub hồ chí minh on 2025-07-01: booked 81000 g, capacity 80000 g")
}
