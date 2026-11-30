package dataset

import (
	"testing"

	"mergerday/internal/date"
)

func d(t *testing.T, s string) date.Date {
	t.Helper()
	v, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestLatestOnOrBefore(t *testing.T) {
	boards, err := NewBoards([]Board[string]{
		{From: d(t, "2025-08-28"), Value: "third"},
		{From: d(t, "2025-06-26"), Value: "first"}, // unsorted on purpose
		{From: d(t, "2025-07-03"), Value: "second"},
	})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		on   string
		want string
		ok   bool
	}{
		{"2025-06-25", "", false},
		{"2025-06-26", "first", true},
		{"2025-07-02", "first", true},
		{"2025-07-03", "second", true},
		{"2025-08-27", "second", true},
		{"2025-08-28", "third", true},
		{"2030-01-01", "third", true},
	}
	for _, c := range cases {
		got, ok := boards.LatestOnOrBefore(d(t, c.on))
		if ok != c.ok || got != c.want {
			t.Errorf("on %s: got %q, %v; want %q, %v", c.on, got, ok, c.want, c.ok)
		}
	}
	if first, ok := boards.First(); !ok || first != d(t, "2025-06-26") {
		t.Errorf("First() = %v, %v", first, ok)
	}
}

func TestBoardsRejectTwoBoardsOnOneDate(t *testing.T) {
	_, err := NewBoards([]Board[int]{{From: d(t, "2025-06-26"), Value: 1}, {From: d(t, "2025-06-26"), Value: 2}})
	if err == nil {
		t.Fatal("want an error for two boards on one date")
	}
}

func TestEmptyBoardsHaveNoBoard(t *testing.T) {
	boards, err := NewBoards[int](nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := boards.LatestOnOrBefore(d(t, "2025-06-26")); ok {
		t.Fatal("no board expected")
	}
	if _, ok := boards.First(); ok {
		t.Fatal("no first board expected")
	}
}
