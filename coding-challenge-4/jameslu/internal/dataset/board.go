package dataset

import (
	"fmt"
	"sort"

	"mergerday/internal/date"
)

// Board is one entry of a dated file: it applies from its date until the next
// board (README 2.1).
type Board[T any] struct {
	From  date.Date
	Value T
}

// Boards are sorted by date, with at most one board per date.
type Boards[T any] []Board[T]

// NewBoards sorts the boards and rejects two boards on one date (I-16).
func NewBoards[T any](bs []Board[T]) (Boards[T], error) {
	out := make(Boards[T], len(bs))
	copy(out, bs)
	sort.SliceStable(out, func(i, j int) bool { return out[i].From < out[j].From })
	for i := 1; i < len(out); i++ {
		if out[i].From == out[i-1].From {
			return nil, fmt.Errorf("two boards on %s", out[i].From)
		}
	}
	return out, nil
}

// LatestOnOrBefore returns the board that applies on day d: the latest one
// dated on or before d. It is the one lookup for fuel prices (by order date)
// and hub capacity (by pickup day).
func (b Boards[T]) LatestOnOrBefore(d date.Date) (T, bool) {
	i := sort.Search(len(b), func(i int) bool { return b[i].From > d })
	if i == 0 {
		var zero T
		return zero, false
	}
	return b[i-1].Value, true
}

// First returns the date of the earliest board.
func (b Boards[T]) First() (date.Date, bool) {
	if len(b) == 0 {
		return 0, false
	}
	return b[0].From, true
}
