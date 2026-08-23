package report

import (
	"fmt"
	"strings"
)

// Row is one line of a Table. Cells are joined with two spaces and columns
// are aligned automatically.
type Row struct {
	Cells []string
}

// Table accumulates rows and renders a simple aligned table.
type Table struct {
	Header []string
	Rows   []Row
}

// Add appends a row with the same number of cells as the header.
func (t *Table) Add(cells ...string) {
	t.Rows = append(t.Rows, Row{Cells: cells})
}

// String renders the table with two-space separation and right-aligned
// numeric-ish columns. The header is followed by a dashed separator.
func (t *Table) String() string {
	if len(t.Header) == 0 {
		return ""
	}
	widths := make([]int, len(t.Header))
	for i, h := range t.Header {
		widths[i] = len(h)
	}
	for _, r := range t.Rows {
		for i, c := range r.Cells {
			if i < len(widths) && len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	var b strings.Builder
	b.WriteString(t.renderCells(t.Header, widths, AlignLeft))
	b.WriteString("\n")
	sep := make([]string, len(widths))
	for i, w := range widths {
		sep[i] = strings.Repeat("-", w)
	}
	b.WriteString(strings.Join(sep, "  "))
	for _, r := range t.Rows {
		b.WriteString("\n")
		b.WriteString(t.renderCells(r.Cells, widths, AlignRight))
	}
	return b.String()
}

func (t *Table) renderCells(cells []string, widths []int, align func(string, int) string) string {
	parts := make([]string, len(widths))
	for i := range widths {
		cell := ""
		if i < len(cells) {
			cell = cells[i]
		}
		parts[i] = align(cell, widths[i])
	}
	return strings.Join(parts, "  ")
}

// Rule renders a horizontal line of the given width for section separators.
func Rule(width int) string {
	if width <= 0 {
		return ""
	}
	return strings.Repeat("=", width)
}

// Section wraps a heading with a rule above and below.
func Section(title string) string {
	return fmt.Sprintf("\n%s\n%s\n", title, Rule(len(title)))
}
