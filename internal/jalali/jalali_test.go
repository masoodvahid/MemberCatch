package jalali

import (
	"testing"
	"time"
)

func TestKnownDates(t *testing.T) {
	cases := []struct{ g, j [3]int }{
		{[3]int{2026, 12, 12}, [3]int{1405, 9, 21}},
		{[3]int{2024, 3, 20}, [3]int{1403, 1, 1}},
		{[3]int{2025, 3, 21}, [3]int{1404, 1, 1}},
		{[3]int{2000, 2, 29}, [3]int{1378, 12, 10}},
	}
	for _, c := range cases {
		y, m, d := FromGregorian(c.g[0], c.g[1], c.g[2])
		if [3]int{y, m, d} != c.j {
			t.Errorf("%v -> %d/%d/%d want %v", c.g, y, m, d, c.j)
		}
		gy, gm, gd := ToGregorian(c.j[0], c.j[1], c.j[2])
		if [3]int{gy, gm, gd} != c.g {
			t.Errorf("%v -> %d-%d-%d want %v", c.j, gy, gm, gd, c.g)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	d := time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 365*20; i++ {
		y, m, dd := FromGregorian(d.Year(), int(d.Month()), d.Day())
		gy, gm, gd := ToGregorian(y, m, dd)
		if gy != d.Year() || gm != int(d.Month()) || gd != d.Day() {
			t.Fatalf("round trip failed at %v", d)
		}
		d = d.AddDate(0, 0, 1)
	}
}

func TestTehranFormat(t *testing.T) {
	// 22:00 UTC on 2026-12-11 is 01:30 on 2026-12-12 in Tehran
	if got := Date(time.Date(2026, 12, 11, 22, 0, 0, 0, time.UTC)); got != "1405/09/21" {
		t.Fatal(got)
	}
}
