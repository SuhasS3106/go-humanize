package humanize

import (
	"math"
	"testing"
)

func TestPercent(t *testing.T) {
	tests := []struct {
		in   float64
		want string
	}{
		{0.5, "50%"},
		{0.256, "25.6%"},
		{1, "100%"},
		{0, "0%"},
		{-0.125, "-12.5%"},
		{0.0004, "0%"},
		{-0.0004, "0%"},
		{math.NaN(), "NaN%"},
		{math.Inf(1), "Inf%"},
		{math.Inf(-1), "-Inf%"},
	}
	for _, tt := range tests {
		if got := Percent(tt.in); got != tt.want {
			t.Errorf("Percent(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
