package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFontIntegrity(t *testing.T) {
	for name, f := range fonts {
		if f.Rows < 3 {
			t.Errorf("%s: too few rows: %d", name, f.Rows)
		}
		for _, r := range "0123456789: " {
			g := f.Glyph(r)
			if g == nil {
				t.Fatalf("%s: missing glyph %q", name, r)
			}
			if len(g) != f.Rows {
				t.Errorf("%s: glyph %q has %d rows, want %d", name, r, len(g), f.Rows)
			}
			w := utf8.RuneCountInString(g[0])
			if w == 0 {
				t.Errorf("%s: glyph %q has zero width", name, r)
			}
			for i, row := range g {
				if n := utf8.RuneCountInString(row); n != w {
					t.Errorf("%s: glyph %q row %d width %d, want %d (%q)", name, r, i, n, w, row)
				}
			}
		}
	}
}

func TestFontsFitClassicTerminal(t *testing.T) {
	// Every font must fit a classic 80x24 terminal for HH:MM:SS.
	for _, name := range fontOrder {
		f := fonts[name]
		w, h := f.Measure("88:88:88")
		if w > 78 {
			t.Errorf("%s: width %d does not fit 80 columns", name, w)
		}
		if h > 14 {
			t.Errorf("%s: height %d leaves no room for date/bar", name, h)
		}
	}
}

func TestPrintFonts(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	var b strings.Builder
	for _, name := range fontOrder {
		f := fonts[name]
		b.WriteString("\n[" + name + "]\n\n")
		rows := f.Render("0123456789")
		for _, row := range rows {
			b.WriteString(string(row) + "\n")
		}
		b.WriteString("\n")
	}
	t.Log("\n" + b.String())
}
