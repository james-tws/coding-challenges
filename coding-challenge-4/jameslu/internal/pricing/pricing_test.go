package pricing

import (
	"math"
	"testing"

	"mergerday/internal/dataset"
)

// exampleFees is ../data/fees.json written out by hand.
var exampleFees = dataset.Fees{
	FirstBlockG: 1000,
	ExtraBlockG: 500,
	Lanes: map[string]dataset.Lane{
		LOCAL:         {FirstBlock: 15000, PerExtraBlock: 3000, Vehicle: "motorbike", TransitDays: 0},
		SAME_PROVINCE: {FirstBlock: 22000, PerExtraBlock: 4000, Vehicle: "motorbike", TransitDays: 1},
		SAME_REGION:   {FirstBlock: 30000, PerExtraBlock: 5000, Vehicle: "truck", TransitDays: 2},
		CROSS_REGION:  {FirstBlock: 38000, PerExtraBlock: 6000, Vehicle: "truck", TransitDays: 3},
	},
	Fuel: map[string]dataset.Fuel{
		"motorbike": {Type: "petrol", ReferencePrice: 20000},
		"truck":     {Type: "diesel", ReferencePrice: 18000},
	},
	SurchargePercentPerStep: 3,
	CapPercent:              15,
}

func TestLane(t *testing.T) {
	hcm := func(unit string) Place { return Place{Province: "hồ chí minh", Region: "nam", Unit: unit} }
	cases := []struct {
		why      string
		from, to Place
		want     string
	}{
		{"order-0001: Bình Dương → Hồ Chí Minh", Place{"bình dương", "nam", "thủ dầu một"}, hcm("1"), SAME_REGION},
		{"order-0005: Hà Nội → Hồ Chí Minh", Place{"hà nội", "bắc", "hoàn kiếm"}, hcm("1"), CROSS_REGION},
		{"order-0002: Quận 1 → Q.1", hcm("1"), hcm("1"), LOCAL},
		{"order-0003: Quận 1 → Quận 7", hcm("1"), hcm("7"), SAME_PROVINCE},
		{"order-0009 after the merger: Sài Gòn → Bến Thành", hcm("sài gòn"), hcm("bến thành"), SAME_PROVINCE},
		{"order-0010 after the merger: Tân Hưng → Tân Hưng", hcm("tân hưng"), hcm("tân hưng"), LOCAL},
		{"same unit name in two provinces is not LOCAL", Place{"đồng nai", "nam", "1"}, hcm("1"), SAME_REGION},
		{"same unit name in two regions", Place{"hà nội", "bắc", "1"}, hcm("1"), CROSS_REGION},
	}
	for _, c := range cases {
		if got := Lane(c.from, c.to); got != c.want {
			t.Errorf("%s: got %s, want %s", c.why, got, c.want)
		}
	}
}

func TestChargeable(t *testing.T) {
	cases := []struct {
		why     string
		weightG int64
		dims    *Dims
		want    int64
	}{
		{"no dimensions: the weight", 1500, nil, 1500},
		{"order-0006: 30×20×20 / 5 = 2,400 beats 800", 800, &Dims{30, 20, 20}, 2400},
		{"volume smaller than the weight", 2200, &Dims{10, 10, 10}, 2200},
		{"10×10×11 / 5 = 220 exactly", 100, &Dims{10, 10, 11}, 220},
		{"1×1×1 / 5 rounds up to 1 g", 1, &Dims{1, 1, 1}, 1},
		{"3×1×1 / 5 = 0.6 rounds up to 1 g", 1, &Dims{3, 1, 1}, 1},
		{"7×1×1 / 5 = 1.4 rounds up to 2 g", 1, &Dims{7, 1, 1}, 2},
		{"equal weight and volume", 2400, &Dims{30, 20, 20}, 2400},
	}
	for _, c := range cases {
		if got := Chargeable(c.weightG, c.dims); got != c.want {
			t.Errorf("%s: got %d, want %d", c.why, got, c.want)
		}
	}
	if got := Chargeable(1, &Dims{math.MaxInt64, math.MaxInt64, 2}); got <= 0 {
		t.Errorf("huge dimensions must saturate, not overflow: got %d", got)
	}
}

func TestBase(t *testing.T) {
	cases := []struct {
		why        string
		chargeable int64
		lane       string
		want       int64
	}{
		{"order-0001: 1,500 g = first block + 1", 1500, SAME_REGION, 35000},
		{"order-0002: 800 g, first block only", 800, LOCAL, 15000},
		{"order-0003: 2,200 g = first block + 3 started blocks", 2200, SAME_PROVINCE, 34000},
		{"order-0005: exactly the first block", 1000, CROSS_REGION, 38000},
		{"one gram over the first block starts a block", 1001, CROSS_REGION, 44000},
		{"exact multiple of the extra block", 2000, CROSS_REGION, 50000},
		{"order-0006: 2,400 g", 2400, LOCAL, 24000},
		{"order-0011: 25,000 g = 48 extra blocks", 25000, SAME_PROVINCE, 214000},
		{"order-0016: 15,000 g = 28 extra blocks", 15000, SAME_PROVINCE, 134000},
		{"1 g", 1, LOCAL, 15000},
	}
	for _, c := range cases {
		if got := Base(c.chargeable, &exampleFees, c.lane); got != c.want {
			t.Errorf("%s: got %d, want %d", c.why, got, c.want)
		}
	}
}

func TestBaseReadsBlockSizesFromData(t *testing.T) {
	fees := exampleFees
	fees.FirstBlockG, fees.ExtraBlockG = 2000, 1000
	// 2,500 g: 500 g over 2,000, one started 1,000 g block.
	if got := Base(2500, &fees, SAME_REGION); got != 35000 {
		t.Errorf("got %d, want 35000", got)
	}
	if got := Base(2000, &fees, SAME_REGION); got != 30000 {
		t.Errorf("got %d, want 30000", got)
	}
}

func TestSurcharge(t *testing.T) {
	cases := []struct {
		why         string
		base, price int64
		vehicle     string
		want        int64
	}{
		{"order-0001: diesel 19,707, 1 step, 3% of 35,000", 35000, 19707, "truck", 1050},
		{"order-0002: petrol 21,507, 1 step, 3% of 15,000", 15000, 21507, "motorbike", 450},
		{"order-0003: 3% of 34,000", 34000, 21507, "motorbike", 1020},
		{"order-0007: petrol 19,906 below the reference", 26000, 19906, "motorbike", 0},
		{"order-0019: diesel 20,480, 2 steps, 6% of 34,000", 34000, 20480, "truck", 2040},
		{"order-0020: 6% of 22,000", 22000, 20480, "truck", 1320},
		{"order-0021: 6% of 38,000", 38000, 20480, "truck", 2280},
		{"price equal to the reference", 35000, 18000, "truck", 0},
		{"999 above: no full step", 35000, 18999, "truck", 0},
		{"1,000 above: one step", 35000, 19000, "truck", 1050},
		{"5 steps reach the cap exactly: 15%", 35000, 23000, "truck", 5250},
		{"10 steps are capped at 15%", 35000, 28000, "truck", 5250},
		{"rounded down: 3% of 15,001 = 450.03", 15001, 21000, "motorbike", 450},
		{"rounded down: 3% of 15,033 = 450.99", 15033, 21000, "motorbike", 450},
	}
	for _, c := range cases {
		if got := Surcharge(c.base, c.price, &exampleFees, c.vehicle); got != c.want {
			t.Errorf("%s: got %d, want %d", c.why, got, c.want)
		}
	}
}

func TestSurchargeReadsStepAndCapFromData(t *testing.T) {
	fees := exampleFees
	fees.SurchargePercentPerStep, fees.CapPercent = 2, 5
	fees.Fuel = map[string]dataset.Fuel{"truck": {Type: "diesel", ReferencePrice: 10000}}
	// 3 steps × 2% = 6%, capped at 5% of 20,000.
	if got := Surcharge(20000, 13500, &fees, "truck"); got != 1000 {
		t.Errorf("got %d, want 1000", got)
	}
	// 2 steps × 2% = 4% of 20,000.
	if got := Surcharge(20000, 12000, &fees, "truck"); got != 800 {
		t.Errorf("got %d, want 800", got)
	}
}

func TestTotal(t *testing.T) {
	cases := []struct {
		base, surcharge, want int64
	}{
		{35000, 1050, 36000},   // order-0001: 36,050
		{15000, 450, 15000},    // order-0002: 15,450
		{24000, 720, 25000},    // order-0006: 24,720
		{38000, 1140, 39000},   // order-0005: 39,140
		{214000, 6420, 220000}, // order-0011: 220,420
		{36000, 500, 37000},    // half rounds up
		{36000, 499, 36000},    // below half rounds down
		{26000, 0, 26000},      // already whole
		{0, 0, 0},
	}
	for _, c := range cases {
		if got := Total(c.base, c.surcharge); got != c.want {
			t.Errorf("Total(%d, %d) = %d, want %d", c.base, c.surcharge, got, c.want)
		}
	}
}

func TestLaneNamesMatchTheLoader(t *testing.T) {
	want := []string{LOCAL, SAME_PROVINCE, SAME_REGION, CROSS_REGION}
	if len(dataset.LaneNames) != len(want) {
		t.Fatalf("loader checks %v", dataset.LaneNames)
	}
	for i := range want {
		if dataset.LaneNames[i] != want[i] {
			t.Errorf("loader checks %v, pricing uses %v", dataset.LaneNames, want)
		}
	}
}
