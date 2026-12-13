// Package pricing holds the pricing steps of README 2.2, each a pure function
// of its inputs: lane → chargeable weight → base fee → fuel surcharge → total.
// Fees, block sizes and fuel settings come from fees.json; the
// constants below come from the brief, which states them as rules, not data.
package pricing

import (
	"math"

	"mergerday/internal/dataset"
	"mergerday/internal/num"
)

// Rules the brief fixes (README 2.2.2–2.2.4).
const (
	VolumeDivisor  = 5    // volume_g = L × W × H / 5, rounded up
	FuelStepVND    = 1000 // a surcharge step per full 1,000 VND above the reference
	TotalRoundsVND = 1000 // the total is rounded to the nearest 1,000 VND, half up
	Percent        = 100  // the surcharge settings are percents of the base
)

// Lane names (README 2.2.1).
const (
	LOCAL         = "LOCAL"
	SAME_PROVINCE = "SAME_PROVINCE"
	SAME_REGION   = "SAME_REGION"
	CROSS_REGION  = "CROSS_REGION"
)

// Place is what the lane compares. Unit is the district before the merger and
// the ward after it; the caller chooses, so this function knows no dates.
type Place struct {
	Province, Region, Unit string
}

// Lane says how two places relate (README 2.2.1).
func Lane(from, to Place) string {
	switch {
	case from.Province != to.Province && from.Region != to.Region:
		return CROSS_REGION
	case from.Province != to.Province:
		return SAME_REGION
	case from.Unit != to.Unit:
		return SAME_PROVINCE
	default:
		return LOCAL
	}
}

// Dims are the three dimensions of a parcel in cm.
type Dims struct {
	LengthCM, WidthCM, HeightCM int64
}

// Chargeable is the larger of the actual and the volume weight, in grams. The
// volume weight is rounded up to a gram. With no dimensions it is the weight.
func Chargeable(weightG int64, dims *Dims) int64 {
	if dims == nil {
		return weightG
	}
	volume := num.CeilDiv(num.SatMul(num.SatMul(dims.LengthCM, dims.WidthCM), dims.HeightCM), VolumeDivisor)
	return max(weightG, volume)
}

// Base is the fee of a lane: the first block, plus one extra block for every
// started extra block after it.
func Base(chargeableG int64, fees *dataset.Fees, lane string) int64 {
	l := fees.Lanes[lane]
	if chargeableG <= fees.FirstBlockG {
		return l.FirstBlock
	}
	blocks := num.CeilDiv(chargeableG-fees.FirstBlockG, fees.ExtraBlockG)
	return satAdd(l.FirstBlock, num.SatMul(blocks, l.PerExtraBlock))
}

// Surcharge is the fuel surcharge of a vehicle at a fuel price: a percent of
// the base for each full step above the reference, capped, rounded down.
func Surcharge(base, fuelPrice int64, fees *dataset.Fees, vehicle string) int64 {
	above := fuelPrice - fees.Fuel[vehicle].ReferencePrice
	if above < FuelStepVND {
		return 0
	}
	percent := min(num.SatMul(above/FuelStepVND, fees.SurchargePercentPerStep), fees.CapPercent)
	return num.SatMul(base, percent) / Percent
}

// Total is base plus surcharge, rounded to the nearest 1,000 VND, half up.
func Total(base, surcharge int64) int64 {
	sum := satAdd(base, surcharge)
	return satAdd(sum, TotalRoundsVND/2) / TotalRoundsVND * TotalRoundsVND
}

func satAdd(a, b int64) int64 {
	if a > math.MaxInt64-b {
		return math.MaxInt64
	}
	return a + b
}
