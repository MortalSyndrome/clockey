package main

import (
	"strings"
	"unicode/utf8"
)

// Font is a set of big-digit glyphs used to draw the clock.
type Font struct {
	Name  string
	Desc  string
	Rows  int
	Gap   int
	chars map[rune][]string
}

// Glyph returns the rows of a glyph, or nil when the font lacks it.
func (f *Font) Glyph(r rune) []string { return f.chars[r] }

// Render lays out a string (digits, ':' and ' ') as rows of runes.
func (f *Font) Render(s string) [][]rune {
	out := make([][]rune, f.Rows)
	first := true
	for _, r := range s {
		g := f.chars[r]
		if g == nil {
			g = f.chars[' ']
		}
		if g == nil {
			continue
		}
		if !first {
			for i := range out {
				out[i] = append(out[i], []rune(strings.Repeat(" ", f.Gap))...)
			}
		}
		first = false
		for i := 0; i < f.Rows; i++ {
			row := g[i]
			out[i] = append(out[i], []rune(row)...)
		}
	}
	return out
}

// Measure returns the rendered width and height of s in this font.
func (f *Font) Measure(s string) (int, int) {
	w := 0
	n := 0
	for _, r := range s {
		if f.chars[r] == nil && f.chars[' '] == nil {
			continue
		}
		w += utf8.RuneCountInString(f.chars[r][0])
		n++
	}
	if n > 1 {
		w += f.Gap * (n - 1)
	}
	return w, f.Rows
}

// newFont builds a font from literal glyph definitions, padding every glyph to
// its own widest row so hand-written art never misaligns.
func newFont(name, desc string, gap int, rows int, glyphs map[rune][]string) *Font {
	f := &Font{Name: name, Desc: desc, Rows: rows, Gap: gap, chars: map[rune][]string{}}
	for r, g := range glyphs {
		gn := make([]string, rows)
		for i := 0; i < rows; i++ {
			if i < len(g) {
				gn[i] = g[i]
			}
		}
		w := 0
		for _, row := range gn {
			if n := utf8.RuneCountInString(row); n > w {
				w = n
			}
		}
		for i, row := range gn {
			if n := utf8.RuneCountInString(row); n < w {
				gn[i] = row + strings.Repeat(" ", w-n)
			}
		}
		f.chars[r] = gn
	}
	return f
}

var fonts = map[string]*Font{}
var fontOrder = []string{"shadow", "block", "rounded", "lcd", "mini"}

func init() {
	buildFonts()
}

// ---------------------------------------------------------------------------
// Pixel-grid source for procedural fonts
// ---------------------------------------------------------------------------

var pixelDigits = map[rune][]string{
	'0': {"111", "101", "101", "101", "111"},
	'1': {"010", "110", "010", "010", "111"},
	'2': {"111", "001", "111", "100", "111"},
	'3': {"111", "001", "111", "001", "111"},
	'4': {"101", "101", "111", "001", "001"},
	'5': {"111", "100", "111", "001", "111"},
	'6': {"111", "100", "111", "101", "111"},
	'7': {"111", "001", "010", "010", "010"},
	'8': {"111", "101", "111", "101", "111"},
	'9': {"111", "101", "111", "001", "111"},
}

func px(grid []string, r, c int) bool {
	if r < 0 || r >= len(grid) || c < 0 || c >= 3 {
		return false
	}
	return grid[r][c] == '1'
}

// blockFont draws each pixel as a chunky 2-character block (5 rows tall).
func blockFont() *Font {
	g := map[rune][]string{}
	for d, grid := range pixelDigits {
		rows := make([]string, 5)
		for r := 0; r < 5; r++ {
			var b strings.Builder
			for c := 0; c < 3; c++ {
				if px(grid, r, c) {
					b.WriteString("██")
				} else {
					b.WriteString("  ")
				}
			}
			rows[r] = b.String()
		}
		g[d] = rows
	}
	g[':'] = []string{"  ", "██", "  ", "██", "  "}
	g[' '] = []string{"  ", "  ", "  ", "  ", "  "}
	return newFont("block", "chunky solid pixel blocks", 2, 5, g)
}

// miniFont packs a 3x5 grid into 3 rows using half blocks.
func miniFont() *Font {
	g := map[rune][]string{}
	for d, grid := range pixelDigits {
		rows := make([]string, 3)
		for r := 0; r < 3; r++ {
			var b strings.Builder
			for c := 0; c < 3; c++ {
				top := px(grid, r*2, c)
				bot := px(grid, r*2+1, c)
				switch {
				case top && bot:
					b.WriteRune('█')
				case top:
					b.WriteRune('▀')
				case bot:
					b.WriteRune('▄')
				default:
					b.WriteRune(' ')
				}
			}
			rows[r] = b.String()
		}
		g[d] = rows
	}
	g[':'] = []string{"▄", " ", "▄"}
	g[' '] = []string{" ", " ", " "}
	return newFont("mini", "tiny 3-row clock for small terminals", 1, 3, g)
}

// ---------------------------------------------------------------------------
// Hand-crafted fonts
// ---------------------------------------------------------------------------

func shadowFont() *Font {
	g := map[rune][]string{
		'0': {
			" ██████╗ ",
			"██╔═████╗",
			"██║██╔██║",
			"████╔╝██║",
			"╚██████╔╝",
			" ╚═════╝ ",
		},
		'1': {
			" ██╗",
			"███║",
			"╚██║",
			" ██║",
			" ██║",
			" ╚═╝",
		},
		'2': {
			"██████╗ ",
			"╚════██╗",
			" █████╔╝",
			"██╔═══╝ ",
			"███████╗",
			"╚══════╝",
		},
		'3': {
			"██████╗ ",
			"╚════██╗",
			" █████╔╝",
			" ╚═══██╗",
			"██████╔╝",
			"╚═════╝ ",
		},
		'4': {
			"██╗  ██╗",
			"██║  ██║",
			"███████║",
			"╚════██║",
			"     ██║",
			"     ╚═╝",
		},
		'5': {
			"███████╗",
			"██╔════╝",
			"███████╗",
			"╚════██║",
			"███████║",
			"╚══════╝",
		},
		'6': {
			" ██████╗ ",
			"██╔════╝ ",
			"███████╗ ",
			"██╔═══██╗",
			"╚██████╔╝",
			" ╚═════╝ ",
		},
		'7': {
			"███████╗",
			"╚════██║",
			"    ██╔╝",
			"   ██╔╝ ",
			"  ██╔╝  ",
			"  ╚═╝   ",
		},
		'8': {
			" █████╗ ",
			"██╔══██╗",
			"╚█████╔╝",
			"██╔══██╗",
			"╚█████╔╝",
			" ╚════╝ ",
		},
		'9': {
			" ██████╗ ",
			"██╔═══██╗",
			"╚███████║",
			" ╚════██║",
			" ██████╔╝",
			" ╚═════╝ ",
		},
		':': {
			"  ",
			"██",
			"██",
			"  ",
			"██",
			"██",
		},
		' ': {" ", " ", " ", " ", " ", " "},
	}
	g[' '] = []string{"  ", "  ", "  ", "  ", "  ", "  "}
	return newFont("shadow", "classic ANSI-shadow blocks, like a deluxe tty-clock", 1, 6, g)
}

func roundedFont() *Font {
	g := map[rune][]string{
		'0': {"╭──╮", "│  │", "│  │", "│  │", "╰──╯"},
		'1': {"   ╷", "   │", "   │", "   │", "   ╵"},
		'2': {"╭──╮", "   │", "╭──╯", "│   ", "╰───"},
		'3': {"╭──╮", "   │", "───┤", "   │", "╰──╯"},
		'4': {"│  │", "│  │", "╰──┤", "   │", "   ╵"},
		'5': {"╭───", "│   ", "╰──╮", "   │", "╰──╯"},
		'6': {"╭───", "│   ", "╰──╮", "│  │", "╰──╯"},
		'7': {"╭──╮", "   │", "   │", "   │", "   │"},
		'8': {"╭──╮", "│  │", "├──┤", "│  │", "╰──╯"},
		'9': {"╭──╮", "│  │", "╰──┤", "   │", "   ╵"},
		':': {" ", "●", " ", "●", " "},
		' ': {" ", " ", " ", " ", " "},
	}
	return newFont("rounded", "thin rounded box-drawing lines", 2, 5, g)
}

func lcdFont() *Font {
	g := map[rune][]string{
		'0': {"━━━", "┃ ┃", "   ", "┃ ┃", "━━━"},
		'1': {"  ┃", "  ┃", "  ┃", "  ┃", "  ┃"},
		'2': {"━━━", "  ┃", "━━━", "┃  ", "━━━"},
		'3': {"━━━", "  ┃", "━━━", "  ┃", "━━━"},
		'4': {"┃ ┃", "┃ ┃", "━━━", "  ┃", "  ┃"},
		'5': {"━━━", "┃  ", "━━━", "  ┃", "━━━"},
		'6': {"━━━", "┃  ", "━━━", "┃ ┃", "━━━"},
		'7': {"━━━", "  ┃", "  ┃", "  ┃", "  ┃"},
		'8': {"━━━", "┃ ┃", "━━━", "┃ ┃", "━━━"},
		'9': {"━━━", "┃ ┃", "━━━", "  ┃", "━━━"},
		':': {" ", "●", " ", "●", " "},
		' ': {" ", " ", " ", " ", " "},
	}
	return newFont("lcd", "retro seven-segment digital watch", 2, 5, g)
}

func buildFonts() {
	fonts = map[string]*Font{}
	for _, f := range []*Font{shadowFont(), blockFont(), roundedFont(), lcdFont(), miniFont()} {
		fonts[f.Name] = f
	}
}

// lookupFont returns the font by name, falling back to shadow.
func lookupFont(name string) *Font {
	if f, ok := fonts[strings.ToLower(strings.TrimSpace(name))]; ok {
		return f
	}
	return fonts["shadow"]
}

// sampleTimeString is used to measure whether a font fits the terminal.
func sampleTimeString(use24 bool, seconds bool) string {
	if seconds {
		return "88:88:88"
	}
	return "88:88"
}

// pickFont returns the chosen font, shrinking to a smaller one when the clock
// would not fit the available box. Explicit choice always wins while it fits.
func pickFont(chosen string, maxW, maxH int, sample string, shrink bool) *Font {
	f := lookupFont(chosen)
	if !shrink {
		return f
	}
	start := 0
	for i, n := range fontOrder {
		if n == f.Name {
			start = i
			break
		}
	}
	for i := start; i < len(fontOrder); i++ {
		cand := fonts[fontOrder[i]]
		w, h := cand.Measure(sample)
		if w <= maxW && h <= maxH {
			return cand
		}
	}
	return fonts["mini"]
}

func listFonts() string {
	var b strings.Builder
	b.WriteString("Available fonts:\n\n")
	for _, n := range fontOrder {
		f := fonts[n]
		b.WriteString("  " + n + " — " + f.Desc + "\n")
		rows := f.Render("12:34")
		for _, row := range rows {
			b.WriteString("    ")
			b.WriteString(strings.TrimRight(string(row), " "))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}
