// Package quote writes one output line (README 2.7) with the keys in the
// brief's order and every number as a JSON integer.
package quote

import (
	"strconv"
	"unicode/utf8"

	"mergerday/internal/date"
)

// Quote is one output line. Reason is empty for a quoted order.
type Quote struct {
	OrderID string
	Reason  string

	Lane                                string
	ChargeableG, Base, Surcharge, Total int64
	HasDistance                         bool // false before the distance rule: distance_km is null
	DistanceKm                          int64
	Pickup, Promised                    date.Date

	Duplicate bool
}

// Rejected is the line of a rejected order: the eight quote values are null.
func Rejected(orderID, reason string) Quote {
	return Quote{OrderID: orderID, Reason: reason}
}

// AppendJSON writes the line, without a newline, in the layout of the brief's
// examples (I-23).
func (q Quote) AppendJSON(b []byte) []byte {
	b = append(b, `{"order_id": `...)
	b = appendString(b, q.OrderID)
	if q.Reason != "" {
		b = append(b, `, "status": "rejected", "lane": null, "chargeable_g": null, "base": null, "surcharge": null, "total": null, "distance_km": null, "pickup_date": null, "promised_date": null, "duplicate": `...)
		b = strconv.AppendBool(b, q.Duplicate)
		b = append(b, `, "reason": `...)
		b = appendString(b, q.Reason)
		return append(b, '}')
	}
	b = append(b, `, "status": "quoted", "lane": `...)
	b = appendString(b, q.Lane)
	b = append(b, `, "chargeable_g": `...)
	b = strconv.AppendInt(b, q.ChargeableG, 10)
	b = append(b, `, "base": `...)
	b = strconv.AppendInt(b, q.Base, 10)
	b = append(b, `, "surcharge": `...)
	b = strconv.AppendInt(b, q.Surcharge, 10)
	b = append(b, `, "total": `...)
	b = strconv.AppendInt(b, q.Total, 10)
	b = append(b, `, "distance_km": `...)
	if q.HasDistance {
		b = strconv.AppendInt(b, q.DistanceKm, 10)
	} else {
		b = append(b, "null"...)
	}
	b = append(b, `, "pickup_date": "`...)
	b = q.Pickup.Append(b)
	b = append(b, `", "promised_date": "`...)
	b = q.Promised.Append(b)
	b = append(b, `", "duplicate": `...)
	b = strconv.AppendBool(b, q.Duplicate)
	return append(b, `, "reason": null}`...)
}

const hex = "0123456789abcdef"

// appendString writes a JSON string. Non-ASCII text is written as is; quotes,
// backslashes, control characters and U+2028/U+2029 are escaped.
func appendString(b []byte, s string) []byte {
	b = append(b, '"')
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch {
			case c == '"' || c == '\\':
				b = append(b, '\\', c)
			case c == '\n':
				b = append(b, '\\', 'n')
			case c == '\r':
				b = append(b, '\\', 'r')
			case c == '\t':
				b = append(b, '\\', 't')
			case c < 0x20:
				b = append(b, '\\', 'u', '0', '0', hex[c>>4], hex[c&0xf])
			default:
				b = append(b, c)
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			b = append(b, `�`...)
		case r == ' ' || r == ' ':
			b = append(b, '\\', 'u', '2', '0', '2', hex[r&0xf])
		default:
			b = append(b, s[i:i+size]...)
		}
		i += size
	}
	return append(b, '"')
}
