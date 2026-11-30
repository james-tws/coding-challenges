package date

import "testing"

func TestParseAndStringRoundTrip(t *testing.T) {
	for _, s := range []string{"1970-01-01", "2025-06-30", "2025-07-01", "2024-02-29", "2025-12-31", "2000-02-29", "2099-12-31"} {
		d, err := Parse(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		if got := d.String(); got != s {
			t.Errorf("round trip %s → %s", s, got)
		}
	}
}

func TestParseRejectsWhatIsNotARealDate(t *testing.T) {
	for _, s := range []string{"", "2025-7-1", "2025-07-1", "2025/07/01", "2025-13-01", "2025-00-10", "2025-02-29", "1900-02-29", "2025-04-31", "2025-07-01T00:00", " 2025-07-01", "abcd-ef-gh"} {
		if _, err := Parse(s); err == nil {
			t.Errorf("%q: want an error", s)
		}
	}
}

func TestDaysAreConsecutiveAcrossMonthAndYearEnds(t *testing.T) {
	cases := []struct {
		from string
		days int
		want string
	}{
		{"2025-06-30", 1, "2025-07-01"},
		{"2025-06-30", 2, "2025-07-02"},
		{"2025-12-31", 1, "2026-01-01"},
		{"2024-02-28", 1, "2024-02-29"},
		{"2025-02-28", 1, "2025-03-01"},
		{"2025-09-08", 6, "2025-09-14"},
		{"2025-07-01", 0, "2025-07-01"},
	}
	for _, c := range cases {
		d, err := Parse(c.from)
		if err != nil {
			t.Fatal(err)
		}
		if got := d.AddDays(c.days).String(); got != c.want {
			t.Errorf("%s + %d = %s, want %s", c.from, c.days, got, c.want)
		}
	}
}

func TestDatesCompareInCalendarOrder(t *testing.T) {
	a, _ := Parse("2025-06-30")
	b, _ := Parse("2025-07-01")
	if !(a < b) || b-a != 1 {
		t.Fatalf("2025-06-30 must be one day before 2025-07-01: %d, %d", a, b)
	}
	if !(b < Never) {
		t.Fatal("Never must be after every real date")
	}
}
