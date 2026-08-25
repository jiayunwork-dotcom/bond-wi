package report

import (
	"fmt"
	"strings"
)

func SummaryLine(label string, value float64, unit string) string {
	head := "bond-wi:"
	if label != "" {
		head = "bond-wi [" + label + "]:"
	}
	return fmt.Sprintf("%s W = %.3f %s", head, value, unit)
}

func RenderSummary(lines []string) string {
	var b strings.Builder
	b.WriteString("\n" + TitleSummary + "\n")
	for _, l := range lines {
		b.WriteString("  " + l + "\n")
	}
	return b.String()
}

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
