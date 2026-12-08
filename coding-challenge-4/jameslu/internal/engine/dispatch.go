package engine

import (
	"fmt"

	"mergerday/internal/date"
	"mergerday/internal/order"
	"mergerday/internal/quote"
)

// slot is one hub on one day. Room is counted per slot, in grams.
type slot struct {
	vehicle, hub string
	day          date.Date
}

// maxSearchDays bounds the pickup search when the data breaks its promises (I-25).
const maxSearchDays = 3660

// Quote answers one order. A repeated order_id gets its first answer again
// with duplicate true, whatever the rest of the order says, and takes no room
// (README 2.8.1). The error is only for data that breaks its promises (I-25).
func (e *Engine) Quote(o order.Order) (quote.Quote, error) {
	if q, seen := e.seen[o.ID]; seen {
		q.Duplicate = true
		return q, nil
	}
	q, err := e.quote(o)
	if err != nil {
		return quote.Quote{}, err
	}
	e.seen[o.ID] = q
	return q, nil
}

func (e *Engine) quote(o order.Order) (quote.Quote, error) {
	p, reason := e.Price(o)
	if reason != "" {
		return quote.Rejected(o.ID, reason), nil
	}
	pickup, reason, err := e.dispatch(o.Date, &p)
	if err != nil {
		return quote.Quote{}, fmt.Errorf("order %q: %w", o.ID, err)
	}
	if reason != "" {
		return quote.Rejected(o.ID, reason), nil
	}
	return quote.Quote{
		OrderID:     o.ID,
		Lane:        p.Lane,
		ChargeableG: p.ChargeableG,
		Base:        p.Base,
		Surcharge:   p.Surcharge,
		Total:       p.Total,
		HasDistance: p.HasDistance,
		DistanceKm:  p.DistanceKm,
		Pickup:      pickup,
		Promised:    pickup.AddDays(p.TransitDays),
	}, nil
}

// dispatch rejects an order heavier than its hub's room on the order date
// (TOO_HEAVY, the last check), then books the first day from the order date
// on whose hub still has room. The hub and the capacity board are those of
// each candidate day (I-21), so an old order that slips past the merger is
// picked up from its new province's hub.
func (e *Engine) dispatch(orderDate date.Date, p *Priced) (date.Date, string, error) {
	if p.ChargeableG > e.capacity(p.Vehicle, e.hub(p.Vehicle, p.Origin, orderDate), orderDate) {
		return 0, TOO_HEAVY, nil
	}
	for day := orderDate; day <= orderDate.AddDays(maxSearchDays); day++ {
		s := slot{vehicle: p.Vehicle, hub: e.hub(p.Vehicle, p.Origin, day), day: day}
		if p.ChargeableG <= e.capacity(s.vehicle, s.hub, day)-e.booked[s] {
			e.booked[s] += p.ChargeableG
			return day, "", nil
		}
	}
	return 0, "", fmt.Errorf("no room within %d days of %s: the capacity data breaks its promises", maxSearchDays, orderDate)
}

// hub is where an order leaves from on a day (README 2.3.1, 2.4.6). A truck
// hub is the origin's region, which the merger does not change. Any other
// vehicle leaves from the origin province, which from the merger date is the
// new province it became.
func (e *Engine) hub(vehicle, origin string, day date.Date) string {
	if vehicle == Truck {
		region, _ := e.data.Region(origin)
		return region
	}
	if day >= e.data.Mapping.Date {
		return e.data.Mapping.NewProvince(origin)
	}
	return origin
}

// capacity is a hub's daily room in grams on a day, from that day's board.
func (e *Engine) capacity(vehicle, hub string, day date.Date) int64 {
	board, ok := e.data.Capacity.LatestOnOrBefore(day)
	if !ok {
		return 0
	}
	return board[vehicle][hub]
}
