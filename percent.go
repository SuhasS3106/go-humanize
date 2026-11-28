package humanize

import (
	"math"
	"strconv"
	"strings"
)

// Percent formats a ratio as a percentage rounded to at most one decimal
// place, omitting a trailing ".0". For example, Percent(0.256) is "25.6%"
// and Percent(0.5) is "50%".
func Percent(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN%"
	case math.IsInf(f, 1):
		return "Inf%"
	case math.IsInf(f, -1):
		return "-Inf%"
	}
	s := strings.TrimSuffix(strconv.FormatFloat(f*100, 'f', 1, 64), ".0")
	if s == "-0" {
		s = "0"
	}
	return s + "%"
}
