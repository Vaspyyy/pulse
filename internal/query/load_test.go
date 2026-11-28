package query

import "testing"

func TestAbove(t *testing.T) {
	for _, c := range []struct {
		pct, limit float64
		want       string
	}{
		{94.2, 90, "94%"}, {90.6, 90, "91%"}, {90.4, 90, "90.4%"}, {90.04, 90, "90.1%"}, {90.9, 90.8, "91%"}, {90.81, 90.8, "91%"}, {91.45, 91.4, "91.5%"},
	} {
		if got := Above(c.pct, c.limit); got != c.want {
			t.Errorf("Above(%v, %v) = %q, want %q", c.pct, c.limit, got, c.want)
		}
	}
}
