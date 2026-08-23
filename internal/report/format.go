package report

import (
	"fmt"
	"math"
	"strconv"
)

// FormatFloat renders a float with three significant digits after the
// decimal point, trimming trailing zeros.
func FormatFloat(v float64) string {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return "n/a"
	}
	return strconv.FormatFloat(v, 'f', 3, 64)
}

// FormatRatio renders a dimensionless ratio with two decimals, used for the
// scaling cross-check table.
func FormatRatio(v float64) string {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return "n/a"
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// FormatSigned keeps the sign on a number that may legitimately be zero or
// negative, e.g. the (usually zero) P=F case.
func FormatSigned(v float64) string {
	return fmt.Sprintf("%+.3f", v)
}

// AlignRight pads a string on the left to the given width.
func AlignRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	pad := make([]byte, width-len(s))
	for i := range pad {
		pad[i] = ' '
	}
	return string(pad) + s
}

// AlignLeft pads a string on the right to the given width.
func AlignLeft(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + fmt.Sprintf("%*s", width-len(s), "")
}

// Truncate shortens long labels to width runes for table cells.
func Truncate(s string, width int) string {
	runes := []rune(s)
	if len(runes) <= width {
		return s
	}
	return string(runes[:width-3]) + "..."
}
