package report

import (
	"fmt"
	"strings"
)

type Row struct {
	Cells []string
}

type Table struct {
	Header []string
	Rows   []Row
}

func (t *Table) Add(cells ...string) {
	t.Rows = append(t.Rows, Row{Cells: cells})
}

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

func Rule(width int) string {
	if width <= 0 {
		return ""
	}
	return strings.Repeat("=", width)
}

func Section(title string) string {
	return fmt.Sprintf("\n%s\n%s\n", title, Rule(len(title)))
}
