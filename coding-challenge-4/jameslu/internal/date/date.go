// Package date is a calendar day with no time of day and no time zone. The
// engine never reads the clock: every date comes from an order or a data file.
package date

import (
	"errors"
	"math"
)

// Date counts days since 1970-01-01 in the proleptic Gregorian calendar, so
// dates compare with < and the next day is d+1.
type Date int32

// Never is later than every real date; a rule that has no start date in the
// data starts on Never.
const Never Date = math.MaxInt32

var errFormat = errors.New("date must be a real day written YYYY-MM-DD")

// Parse reads a YYYY-MM-DD date and rejects days that do not exist.
func Parse(s string) (Date, error) {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return 0, errFormat
	}
	y, ok1 := digits(s[0:4])
	m, ok2 := digits(s[5:7])
	d, ok3 := digits(s[8:10])
	if !ok1 || !ok2 || !ok3 || m < 1 || m > 12 || d < 1 || d > daysIn(y, m) {
		return 0, errFormat
	}
	return fromCivil(y, m, d), nil
}

// AddDays returns the date n days later.
func (d Date) AddDays(n int) Date { return d + Date(n) }

// String writes the date as YYYY-MM-DD.
func (d Date) String() string {
	return string(d.Append(make([]byte, 0, 10)))
}

// Append writes the date as YYYY-MM-DD to b.
func (d Date) Append(b []byte) []byte {
	y, m, day := toCivil(d)
	return append(b,
		byte('0'+y/1000%10), byte('0'+y/100%10), byte('0'+y/10%10), byte('0'+y%10), '-',
		byte('0'+m/10), byte('0'+m%10), '-',
		byte('0'+day/10), byte('0'+day%10))
}

func digits(s string) (int, bool) {
	v := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		v = v*10 + int(c-'0')
	}
	return v, true
}

func daysIn(y, m int) int {
	switch m {
	case 2:
		if y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}

// fromCivil and toCivil follow Howard Hinnant's days_from_civil and
// civil_from_days algorithms (eras of 400 years, years starting in March).
func fromCivil(y, m, d int) Date {
	if m <= 2 {
		y--
	}
	era := y / 400 // y is never negative here (four digits)
	yoe := y - era*400
	mp := (m + 9) % 12
	doy := (153*mp+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return Date(era*146097 + doe - 719468)
}

func toCivil(d Date) (y, m, day int) {
	z := int(d) + 719468
	era := z / 146097
	if z < 0 {
		era = (z - 146096) / 146097
	}
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y = yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	day = doy - (153*mp+2)/5 + 1
	m = mp + 3
	if m > 12 {
		m -= 12
	}
	if m <= 2 {
		y++
	}
	return y, m, day
}
