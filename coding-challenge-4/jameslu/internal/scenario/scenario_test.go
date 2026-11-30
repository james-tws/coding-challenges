package scenario

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

const line0001 = `{"order_id": "order-0001", "status": "quoted", "lane": "SAME_REGION", "chargeable_g": 1500, "base": 35000, "surcharge": 1050, "total": 36000, "distance_km": null, "pickup_date": "2025-06-30", "promised_date": "2025-07-02", "duplicate": false, "reason": null}`

func raws(lines ...string) []json.RawMessage {
	out := make([]json.RawMessage, len(lines))
	for i, l := range lines {
		out[i] = json.RawMessage(l)
	}
	return out
}

func mustContainAll(t *testing.T, diffs []string, parts ...string) {
	t.Helper()
	joined := strings.Join(diffs, "\n")
	for _, p := range parts {
		if !strings.Contains(joined, p) {
			t.Errorf("diff does not mention %q:\n%s", p, joined)
		}
	}
}

func TestCompareIdenticalLinesHasNoDiff(t *testing.T) {
	compact := `{"order_id":"order-0001","status":"quoted","lane":"SAME_REGION","chargeable_g":1500,"base":35000,"surcharge":1050,"total":36000,"distance_km":null,"pickup_date":"2025-06-30","promised_date":"2025-07-02","duplicate":false,"reason":null}`
	if diffs := Compare(raws(line0001), []string{compact}); len(diffs) != 0 {
		t.Fatalf("want no diff, got %v", diffs)
	}
}

func TestCompareFloatNumberIsADiff(t *testing.T) {
	actual := strings.Replace(line0001, `"total": 36000`, `"total": 36000.0`, 1)
	diffs := Compare(raws(line0001), []string{actual})
	mustContainAll(t, diffs, "line 1", "total", "36000", "36000.0")
}

func TestCompareReportsEachDifferentField(t *testing.T) {
	actual := strings.Replace(line0001, `"pickup_date": "2025-06-30"`, `"pickup_date": "2025-07-01"`, 1)
	actual = strings.Replace(actual, `"surcharge": 1050`, `"surcharge": 1000`, 1)
	diffs := Compare(raws(line0001), []string{actual})
	mustContainAll(t, diffs, "pickup_date", `"2025-06-30"`, `"2025-07-01"`, "surcharge", "1050", "1000")
}

func TestCompareKeyOrderIsADiff(t *testing.T) {
	actual := `{"status": "quoted", "order_id": "order-0001", "lane": "SAME_REGION", "chargeable_g": 1500, "base": 35000, "surcharge": 1050, "total": 36000, "distance_km": null, "pickup_date": "2025-06-30", "promised_date": "2025-07-02", "duplicate": false, "reason": null}`
	mustContainAll(t, Compare(raws(line0001), []string{actual}), "key order")
}

func TestCompareMissingAndExtraKeys(t *testing.T) {
	actual := strings.Replace(line0001, `, "reason": null`, `, "note": 1`, 1)
	mustContainAll(t, Compare(raws(line0001), []string{actual}), "reason", "note")
}

func TestCompareMissingAndExtraLines(t *testing.T) {
	mustContainAll(t, Compare(raws(line0001, line0001), []string{line0001}), "line 2", "missing")
	mustContainAll(t, Compare(raws(line0001), []string{line0001, line0001}), "line 2", "unexpected")
}

func TestCompareEscapedStringEqualsPlainString(t *testing.T) {
	expected := strings.Replace(line0001, `"order-0001"`, `"a<b&c"`, 1)
	actual := strings.Replace(line0001, `"order-0001"`, `"a\u003cb\u0026c"`, 1)
	if diffs := Compare(raws(expected), []string{actual}); len(diffs) != 0 {
		t.Fatalf("escaped and plain strings are the same JSON value, got %v", diffs)
	}
}

func TestCompareInvalidJSONIsADiff(t *testing.T) {
	mustContainAll(t, Compare(raws(line0001), []string{`{"order_id": `}), "line 1", "not a JSON object")
}

func TestInputKeepsNumberTokensAndWritesOneLinePerOrder(t *testing.T) {
	b := Block{Orders: raws(
		`{"order_id": "a",
		  "weight_g": 1500.0, "length_cm": 1.5e3}`,
		`{"order_id": "b", "weight_g": 1}`,
	)}
	got, err := Input(b)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"order_id":"a","weight_g":1500.0,"length_cm":1.5e3}` + "\n" + `{"order_id":"b","weight_g":1}` + "\n"
	if string(got) != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestLoadWorkedExamples(t *testing.T) {
	blocks, err := Load(filepath.Join("..", "..", "..", "examples", "worked-examples.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 19 {
		t.Fatalf("want 19 blocks, got %d", len(blocks))
	}
	orders := 0
	for _, b := range blocks {
		if b.Name == "" {
			t.Errorf("block without a name")
		}
		if len(b.Orders) != len(b.Expected) {
			t.Errorf("block %s: %d orders, %d expected lines", b.Name, len(b.Orders), len(b.Expected))
		}
		orders += len(b.Orders)
	}
	if orders != 22 {
		t.Fatalf("want 22 orders, got %d", orders)
	}
}

func TestLoadRejectsAMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Fatal("want an error")
	}
}
