package humanize

import "strconv"

// Ordinal gives you the input number in a rank/ordinal format.
//
// Ordinal(3) -> 3rd
func Ordinal(x int) string {
	// Use the magnitude as unsigned so negatives share the positive rules and
	// math.MinInt doesn't overflow when negated.
	u := uint64(x)
	if x < 0 {
		u = -u
	}
	suffix := "th"
	switch u % 10 {
	case 1:
		if u%100 != 11 {
			suffix = "st"
		}
	case 2:
		if u%100 != 12 {
			suffix = "nd"
		}
	case 3:
		if u%100 != 13 {
			suffix = "rd"
		}
	}
	return strconv.Itoa(x) + suffix
}
