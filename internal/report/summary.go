package report

import (
	"fmt"
	"strings"
)

// SummaryLine is a one-line summary appended to every report so scripts can
// grep a stable token (prefix "bond-wi:") for the headline number.
func SummaryLine(label string, value float64, unit string) string {
	head := "bond-wi:"
	if label != "" {
		head = "bond-wi [" + label + "]:"
	}
	return fmt.Sprintf("%s W = %.3f %s", head, value, unit)
}

// RenderSummary prints the summary section footer.
func RenderSummary(lines []string) string {
	var b strings.Builder
	b.WriteString("\n" + TitleSummary + "\n")
	for _, l := range lines {
		b.WriteString("  " + l + "\n")
	}
	return b.String()
}

// SanityNote builds a short physical-context line: for the given sizes the
// Bond energy sits on which growth law.
func SanityNote(feedUm, productUm float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "F/P ratio %.2f", feedUm/productUm)
	if productUm <= 1 {
		b.WriteString(" (very fine; surface hypothesis dominates)")
	} else if productUm >= 1000 {
		b.WriteString(" (coarse crushing range)")
	} else {
		b.WriteString(" (ball-mill / regrind range)")
	}
	return b.String()
}

// JoinLines wraps a list of sections into one output string.
func JoinLines(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		p = strings.TrimRight(p, "\n")
		if p == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(p)
	}
	return b.String()
}
