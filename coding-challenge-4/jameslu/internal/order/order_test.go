package order

import (
	"math"
	"strings"
	"testing"

	"mergerday/internal/names"
)

const brief0001 = `{"order_id": "order-0001", "created_at": "2025-06-30", "weight_g": 1500,
 "from": {"ward": "Phú Cường", "district": "Thủ Dầu Một", "province": "Bình Dương"},
 "to":   {"ward": "Bến Nghé",  "district": "Quận 1",       "province": "Hồ Chí Minh"}}`

func parse(t *testing.T, line string) Order {
	t.Helper()
	o, err := Parse([]byte(line))
	if err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	return o
}

// withWeight returns the brief's order with the weight_g member replaced; an
// empty value removes the key.
func withWeight(value string) string {
	if value == "" {
		return strings.Replace(brief0001, `"weight_g": 1500,`, ``, 1)
	}
	return strings.Replace(brief0001, `"weight_g": 1500`, `"weight_g": `+value, 1)
}

func withDims(members string) string {
	return strings.Replace(brief0001, `"weight_g": 1500,`, `"weight_g": 1500, `+members, 1)
}

func TestParseTheBriefsOrder(t *testing.T) {
	o := parse(t, brief0001)
	if o.ID != "order-0001" || o.Date.String() != "2025-06-30" {
		t.Errorf("id %q, date %s", o.ID, o.Date)
	}
	if !o.WeightOK || o.WeightG != 1500 || o.HasDims {
		t.Errorf("weight %d ok=%v dims=%v", o.WeightG, o.WeightOK, o.HasDims)
	}
	wantFrom := Address{Province: names.Normalize("Bình Dương"), District: names.Normalize("Thủ Dầu Một"), Ward: names.Normalize("Phú Cường"), HasDistrict: true, HasWard: true}
	if o.From != wantFrom {
		t.Errorf("from %+v, want %+v", o.From, wantFrom)
	}
	if o.To.District != "1" || o.To.Province != "hồ chí minh" {
		t.Errorf("to %+v", o.To)
	}
}

func TestOrderIDIsKeptExactly(t *testing.T) {
	for _, id := range []string{`a "quoted" id`, `back\slash`, `<b>&amp;</b>`, `Đơn hàng 1`, ` spaced `, ``} {
		line := strings.Replace(brief0001, `"order-0001"`, quoteJSON(id), 1)
		if got := parse(t, line).ID; got != id {
			t.Errorf("got %q, want %q", got, id)
		}
	}
}

func quoteJSON(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + r.Replace(s) + `"`
}

func TestWeightMustBeAPositiveWholeNumber(t *testing.T) {
	cases := []struct {
		value string
		ok    bool
		want  int64
	}{
		{"1500", true, 1500},
		{"1500.0", true, 1500},
		{"1.5e3", true, 1500},
		{"1", true, 1},
		{"1e400", true, math.MaxInt64}, // I-02: huge but whole, saturates (becomes TOO_HEAVY later)
		{"", false, 0},                 // missing
		{"null", false, 0},
		{`"1500"`, false, 0},
		{"true", false, 0},
		{"false", false, 0},
		{"1.5", false, 0},
		{"0", false, 0},
		{"-0", false, 0},
		{"-1", false, 0},
		{"0.0", false, 0},
		{"[1500]", false, 0},
		{`{"g": 1500}`, false, 0},
	}
	for _, c := range cases {
		o := parse(t, withWeight(c.value))
		if o.WeightOK != c.ok || (c.ok && o.WeightG != c.want) {
			t.Errorf("weight_g %q: ok=%v g=%d; want ok=%v g=%d", c.value, o.WeightOK, o.WeightG, c.ok, c.want)
		}
	}
}

func TestDimensions(t *testing.T) {
	cases := []struct {
		why     string
		members string
		given   bool
		ok      bool
		l, w, h int64
	}{
		{"none", ``, false, true, 0, 0, 0},
		{"all three", `"length_cm": 30, "width_cm": 20, "height_cm": 20,`, true, true, 30, 20, 20},
		{"all three as 30.0", `"length_cm": 30.0, "width_cm": 2e1, "height_cm": 20,`, true, true, 30, 20, 20},
		{"all null counts as none", `"length_cm": null, "width_cm": null, "height_cm": null,`, false, true, 0, 0, 0},
		{"one alone", `"length_cm": 30,`, true, false, 0, 0, 0},
		{"two alone", `"length_cm": 30, "width_cm": 20,`, true, false, 0, 0, 0},
		{"two and a null", `"length_cm": 30, "width_cm": 20, "height_cm": null,`, true, false, 0, 0, 0},
		{"a zero", `"length_cm": 30, "width_cm": 0, "height_cm": 20,`, true, false, 0, 0, 0},
		{"a negative", `"length_cm": 30, "width_cm": -20, "height_cm": 20,`, true, false, 0, 0, 0},
		{"a fraction", `"length_cm": 30, "width_cm": 20.5, "height_cm": 20,`, true, false, 0, 0, 0},
		{"a string", `"length_cm": 30, "width_cm": "20", "height_cm": 20,`, true, false, 0, 0, 0},
		{"a bool", `"length_cm": 30, "width_cm": true, "height_cm": 20,`, true, false, 0, 0, 0},
		{"a string alone", `"height_cm": "",`, true, false, 0, 0, 0},
	}
	for _, c := range cases {
		o := parse(t, withDims(c.members))
		if o.HasDims != c.given || o.DimsOK != c.ok {
			t.Errorf("%s: given=%v ok=%v; want given=%v ok=%v", c.why, o.HasDims, o.DimsOK, c.given, c.ok)
			continue
		}
		if c.given && c.ok && (o.LengthCM != c.l || o.WidthCM != c.w || o.HeightCM != c.h) {
			t.Errorf("%s: %d×%d×%d", c.why, o.LengthCM, o.WidthCM, o.HeightCM)
		}
	}
}

func TestMissingDistrictAndWard(t *testing.T) {
	cases := []struct {
		from                 string
		hasDistrict, hasWard bool
	}{
		{`{"ward": "Thủ Dầu Một", "province": "Hồ Chí Minh"}`, false, true},
		{`{"ward": "Thủ Dầu Một", "district": "", "province": "Hồ Chí Minh"}`, false, true},
		{`{"ward": "Thủ Dầu Một", "district": "   ", "province": "Hồ Chí Minh"}`, false, true},
		{`{"ward": "Thủ Dầu Một", "district": null, "province": "Hồ Chí Minh"}`, false, true},
		{`{"district": "Thủ Dầu Một", "province": "Bình Dương"}`, true, false},
		{`{"ward": "", "district": "Thủ Dầu Một", "province": "Bình Dương"}`, true, false},
		{`{"ward": null, "district": "Q.", "province": "Bình Dương"}`, true, false},
	}
	for _, c := range cases {
		line := strings.Replace(brief0001, `{"ward": "Phú Cường", "district": "Thủ Dầu Một", "province": "Bình Dương"}`, c.from, 1)
		o := parse(t, line)
		if o.From.HasDistrict != c.hasDistrict || o.From.HasWard != c.hasWard {
			t.Errorf("%s: district=%v ward=%v; want %v, %v", c.from, o.From.HasDistrict, o.From.HasWard, c.hasDistrict, c.hasWard)
		}
	}
}

func TestParseRejectsBrokenLines(t *testing.T) {
	for _, line := range []string{
		`not json`,
		`[]`,
		strings.Replace(brief0001, `"2025-06-30"`, `"2025-6-30"`, 1),
		strings.Replace(brief0001, `"2025-06-30"`, `20250630`, 1),
		`{"order_id": "x", "created_at": "2025-06-30", "weight_g": 1}`,
	} {
		if _, err := Parse([]byte(line)); err == nil {
			t.Errorf("want an error for %s", line)
		}
	}
}
