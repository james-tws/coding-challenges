package engine

import (
	"mergerday/internal/dataset"
	"mergerday/internal/order"
	"mergerday/internal/pricing"
)

// Priced is an order that passed every check before dispatch.
type Priced struct {
	Lane, Vehicle                       string
	ChargeableG, Base, Surcharge, Total int64
	HasDistance                         bool // false before the distance rule
	DistanceKm                          int64
	TransitDays                         int    // the lane's, plus one per full extra_day_km
	Origin                              string // origin province on the order date; dispatch finds the hub from it
}

// inputCheck is one check of README 2.2.5. Each looks at both addresses.
type inputCheck struct {
	reason string
	fails  func(e *Engine, o *order.Order, r *Rules) bool
}

// inputChecks run in this order; the first that fails is the reason.
var inputChecks = []inputCheck{
	{UNKNOWN_PROVINCE, func(e *Engine, o *order.Order, _ *Rules) bool {
		return !e.data.KnownProvince(o.From.Province) || !e.data.KnownProvince(o.To.Province)
	}},
	{MISSING_DISTRICT, func(_ *Engine, o *order.Order, r *Rules) bool {
		return !r.Merged && (!o.From.HasDistrict || !o.To.HasDistrict)
	}},
	{BAD_WEIGHT, func(_ *Engine, o *order.Order, _ *Rules) bool { return !o.WeightOK }},
	{BAD_DIMENSIONS, func(_ *Engine, o *order.Order, _ *Rules) bool { return !o.DimsOK }},
}

// place is an address as the rules of its order date see it.
type place struct {
	province string // the new province after the merger
	unit     string // district before the merger, ward after it: decides LOCAL
	depot    string // an old province: where the distance is measured from
}

// Price runs every check up to the route and prices the order. The reason is
// empty when the order passed; TOO_HEAVY is left to dispatch.
func (e *Engine) Price(o order.Order) (Priced, string) {
	rules, ok := e.RulesFor(o.Date)
	if !ok {
		return Priced{}, NO_PRICE_BOARD
	}
	for _, c := range inputChecks {
		if c.fails(e, &o, &rules) {
			return Priced{}, c.reason
		}
	}
	from, reason := e.resolve(o.From, &rules)
	if reason != "" {
		return Priced{}, reason
	}
	to, reason := e.resolve(o.To, &rules)
	if reason != "" {
		return Priced{}, reason
	}

	fees := &e.data.Fees
	p := Priced{Origin: from.province}
	p.Lane = pricing.Lane(e.lanePlace(from), e.lanePlace(to))
	lane := fees.Lanes[p.Lane]
	p.Vehicle, p.TransitDays = lane.Vehicle, lane.TransitDays

	if rules.DistanceOn {
		km, ok := e.roads.ShortestRoute(from.depot, to.depot)
		if !ok {
			return Priced{}, NO_ROUTE
		}
		p.HasDistance, p.DistanceKm = true, km
		p.Vehicle = Truck
		if km <= e.data.Roads.MotorbikeMaxKm {
			p.Vehicle = Motorbike
		}
		p.TransitDays += int(km / e.data.Roads.ExtraDayKm)
	}

	var dims *pricing.Dims
	if o.HasDims {
		dims = &pricing.Dims{LengthCM: o.LengthCM, WidthCM: o.WidthCM, HeightCM: o.HeightCM}
	}
	p.ChargeableG = pricing.Chargeable(o.WeightG, dims)
	p.Base = pricing.Base(p.ChargeableG, fees, p.Lane)
	p.Surcharge = pricing.Surcharge(p.Base, rules.Fuel[fees.Fuel[p.Vehicle].Type], fees, p.Vehicle)
	p.Total = pricing.Total(p.Base, p.Surcharge)
	return p, ""
}

// resolve reads an address with the rules of the order date (README 2.4).
// Before the merger nothing is converted: the district decides LOCAL and the
// depot is the province. From the merger, an address with a district is in the
// old format and is converted; one without is a new address of the mapping.
func (e *Engine) resolve(a order.Address, r *Rules) (place, string) {
	m := &e.data.Mapping
	switch {
	case !r.Merged:
		return place{province: a.Province, unit: a.District, depot: a.Province}, ""
	case a.HasDistrict:
		to, ok := m.Convert(a.Province, a.District, a.Ward)
		if !ok || !a.HasWard {
			return place{}, UNKNOWN_WARD
		}
		return place{province: to.Province, unit: to.Ward, depot: a.Province}, ""
	default:
		depot, ok := m.Depot(dataset.Address{Province: a.Province, Ward: a.Ward})
		if !ok || !a.HasWard {
			return place{}, UNKNOWN_NEW_ADDRESS
		}
		return place{province: a.Province, unit: a.Ward, depot: depot}, ""
	}
}

func (e *Engine) lanePlace(p place) pricing.Place {
	region, _ := e.data.Region(p.province) // every known province has a region (checked at load)
	return pricing.Place{Province: p.province, Region: region, Unit: p.unit}
}
