package route

import (
	"testing"

	"mergerday/internal/dataset"
	"mergerday/internal/names"
)

var n = names.Normalize

func exampleGraph(t *testing.T) *Graph {
	t.Helper()
	data, err := dataset.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return New(data.Roads.Roads)
}

func TestShortestRouteIsNotTheDirectRoad(t *testing.T) {
	// README 2.5.2: Bình Phước – Đồng Nai is 120 km direct but 85 + 25 = 110 km through Bình Dương.
	g := exampleGraph(t)
	km, ok := g.ShortestRoute(n("Bình Phước"), n("Đồng Nai"))
	if !ok || km != 110 {
		t.Fatalf("got %d, %v; want 110 km", km, ok)
	}
}

func TestShortestRoutesOfTheWorkedExamples(t *testing.T) {
	g := exampleGraph(t)
	cases := []struct {
		a, b string
		want int64
	}{
		{"Đồng Nai", "Hồ Chí Minh", 35}, // order-0018: direct 35 beats 25 + 30
		{"Quảng Nam", "Đà Nẵng", 70},    // order-0019
		{"Hà Nội", "Hồ Chí Minh", 1630}, // order-0021: 155 + 140 + 365 + 95 + 70 + 60 + 380 + 250 + 85 + 30
		{"Hồ Chí Minh", "Hà Nội", 1630}, // both ways
		{"Hồ Chí Minh", "Bình Phước", 115},
		{"Hà Nội", "Thanh Hóa", 155}, // 95 + 60 beats the direct 160
	}
	for _, c := range cases {
		km, ok := g.ShortestRoute(n(c.a), n(c.b))
		if !ok || km != c.want {
			t.Errorf("%s – %s: got %d, %v; want %d", c.a, c.b, km, ok, c.want)
		}
	}
}

func TestSameDepotIsZeroEvenWithoutRoads(t *testing.T) {
	g := exampleGraph(t)
	for _, p := range []string{"Hồ Chí Minh", "Kiên Giang"} { // Kiên Giang has no road (I-13)
		if km, ok := g.ShortestRoute(n(p), n(p)); !ok || km != 0 {
			t.Errorf("%s – %s: got %d, %v; want 0 km", p, p, km, ok)
		}
	}
}

func TestNoRoute(t *testing.T) {
	g := exampleGraph(t)
	if _, ok := g.ShortestRoute(n("Kiên Giang"), n("Hồ Chí Minh")); ok {
		t.Error("a depot that is not in roads.json has no route")
	}
	islands := New([]dataset.Road{{From: "a", To: "b", Km: 10}, {From: "c", To: "d", Km: 5}})
	if _, ok := islands.ShortestRoute("a", "d"); ok {
		t.Error("two components must not be joined")
	}
	if km, ok := islands.ShortestRoute("d", "c"); !ok || km != 5 {
		t.Errorf("d – c: %d, %v", km, ok)
	}
}

func TestLongerChainBeatsShortDirectHop(t *testing.T) {
	g := New([]dataset.Road{
		{From: "a", To: "e", Km: 100},
		{From: "a", To: "b", Km: 10}, {From: "b", To: "c", Km: 10}, {From: "c", To: "d", Km: 10}, {From: "d", To: "e", Km: 10},
		{From: "a", To: "c", Km: 25},
	})
	if km, ok := g.ShortestRoute("e", "a"); !ok || km != 40 {
		t.Errorf("got %d, %v; want 40", km, ok)
	}
}

func TestEachPairIsSearchedOnce(t *testing.T) {
	g := exampleGraph(t)
	for i := 0; i < 3; i++ {
		g.ShortestRoute(n("Hà Nội"), n("Hồ Chí Minh"))
		g.ShortestRoute(n("Hồ Chí Minh"), n("Hà Nội"))
		g.ShortestRoute(n("Kiên Giang"), n("Hồ Chí Minh"))
	}
	if got := g.Searches(); got != 2 {
		t.Errorf("%d searches, want 2 (one per pair, cached both ways, also when there is no route)", got)
	}
}
