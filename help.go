package main

import (
	"strings"
	"time"
)

type hintPair struct{ key, desc string }

var hintPairs = []hintPair{
	{"q", "quit"}, {"t", "theme"}, {"f", "font"}, {"v", "view"},
	{"s", "sec"}, {"b", "bar"}, {"d", "date"}, {"g", "glow"},
	{"a", "flow"}, {"r", "random"}, {"h", "help"},
}

// hintDropOrder lists optional hints in the order they are dropped when the
// terminal is too narrow to show the full footer. "q", "t" and "h" always stay.
var hintDropOrder = []string{"a", "r", "g", "d", "b", "s", "f", "v", "t"}

// drawHints paints a subtle key-hint footer, adapting to narrow terminals.
func (r *renderer) drawHints(cb *Cellbuf, y, W int) {
	th := r.theme
	pairs := make([]hintPair, len(hintPairs))
	copy(pairs, hintPairs)
	maxW := W - 2
	for _, drop := range hintDropOrder {
		if hintLineWidth(pairs) <= maxW {
			break
		}
		for i, p := range pairs {
			if p.key == drop {
				pairs = append(pairs[:i], pairs[i+1:]...)
				break
			}
		}
	}
	total := hintLineWidth(pairs)
	if total > maxW {
		return
	}
	x := (W - total) / 2
	keyCol := lerp(mutedCol(th), th.SampleCycle(0.45+r.flowPhase()), 0.45)
	descCol := mutedCol(th)
	for _, p := range pairs {
		for _, ch := range p.key {
			cb.set(x, y, ch, keyCol, false)
			x++
		}
		x++
		for _, ch := range p.desc {
			cb.set(x, y, ch, descCol, false)
			x++
		}
		x += 2
	}
}

func hintLineWidth(pairs []hintPair) int {
	w := 0
	for i, p := range pairs {
		w += len([]rune(p.key)) + 1 + len([]rune(p.desc))
		if i < len(pairs)-1 {
			w += 2
		}
	}
	return w
}

type helpRow struct{ keys, desc string }

var helpRows = []helpRow{
	{"q  Esc", "quit"},
	{"t  T", "next / previous theme"},
	{"r", "random theme"},
	{"f  F", "next / previous font"},
	{"v  V", "next / previous view"},
	{"s", "toggle seconds"},
	{"d", "toggle date"},
	{"b", "toggle progress bar"},
	{"g", "toggle colon glow"},
	{"a", "toggle gradient flow"},
	{"1  0", "toggle 12h / 24h clock"},
	{"l", "toggle English / Persian date"},
	{"z", "toggle the hint footer"},
	{"h", "close this help"},
}

// drawHelp paints the centred keyboard-shortcuts overlay.
func (r *renderer) drawHelp(cb *Cellbuf, t time.Time, flow float64) {
	th := r.theme
	W, H := cb.W, cb.H
	if W < 30 || H < 11 {
		lines := []string{"q quit", "t theme", "h close"}
		for i, s := range lines {
			x := maxInt(0, (W-len([]rune(s)))/2)
			cb.text(x, H/2-1+i, s, func(int, rune) (RGB, bool) { return mutedCol(th), true }, false)
		}
		return
	}

	rows := helpRows
	// Reserve: top border, title, subtitle, blank, rows..., blank, bottom.
	double := true
	if 2+3+len(rows)+1 > H-1 {
		rows = rows[:maxInt(4, H-1-2-3-1)]
		double = false
	}
	keyW := 0
	descW := 0
	for _, row := range rows {
		if n := len([]rune(row.keys)); n > keyW {
			keyW = n
		}
		if n := len([]rune(row.desc)); n > descW {
			descW = n
		}
	}
	padLeft := 3
	innerW := maxInt(padLeft+keyW+2+descW, 38)
	boxW := innerW + 4 // "│ " + inner + " │"
	if boxW > W-2 {
		boxW = W - 2
		innerW = boxW - 4
	}
	lines := []string{"title", "subtitle", "blank"}
	for _, row := range rows {
		lines = append(lines, "row:"+row.keys+"\x00"+row.desc)
	}
	if double {
		lines = append(lines, "blank")
	}
	boxH := len(lines) + 2
	bx := maxInt(0, (W-boxW)/2)
	by := maxInt(0, (H-boxH)/2)

	// Border with gradient along each line.
	borderCol := func(x int) RGB { return colorAt(th, x-bx, boxW, flow).scale(0.9) }
	top := "╭" + strings.Repeat("─", boxW-2) + "╮"
	bot := "╰" + strings.Repeat("─", boxW-2) + "╯"
	for i, ch := range []rune(top) {
		cb.set(bx+i, by, ch, borderCol(i), false)
	}
	for i, ch := range []rune(bot) {
		cb.set(bx+i, by+boxH-1, ch, borderCol(i), false)
	}
	for ly := 1; ly < boxH-1; ly++ {
		cb.set(bx, by+ly, '│', borderCol(0), false)
		cb.set(bx+boxW-1, by+ly, '│', borderCol(boxW-1), false)
	}

	titleCol := func(i int, _ rune) (RGB, bool) { return colorAt(th, innerW/2-7+i, innerW, flow), true }
	descCol := lerp(mutedCol(th), RGB{255, 255, 255}, 0.22)
	subCol := mutedCol(th)

	rowIdx := 0
	for li, ln := range lines {
		y := by + 1 + li
		switch {
		case ln == "title":
			title := "C L O C K E Y"
			tw := len([]rune(title))
			x := bx + 2 + (innerW-tw)/2
			for i, ch := range []rune(title) {
				col, _ := titleCol(i, ch)
				cb.set(x+i, y, ch, col, true)
			}
		case ln == "subtitle":
			sub := "—  keyboard shortcuts  —"
			sw := len([]rune(sub))
			if sw > innerW {
				sub = "keyboard shortcuts"
				sw = len([]rune(sub))
			}
			x := bx + 2 + (innerW-sw)/2
			for i, ch := range []rune(sub) {
				cb.set(x+i, y, ch, subCol, false)
			}
		case strings.HasPrefix(ln, "row:"):
			body := ln[4:]
			parts := strings.SplitN(body, "\x00", 2)
			keys, desc := parts[0], parts[1]
			rowIdx++
			kx := bx + 2 + padLeft
			keyBase := colorAt(th, (rowIdx*7)%maxInt(1, innerW), innerW, flow)
			keyCol := lerp(keyBase, RGB{255, 255, 255}, 0.25)
			for i, ch := range []rune(keys) {
				cb.set(kx+i, y, ch, keyCol, true)
			}
			dx := bx + 2 + padLeft + keyW + 2
			for i, ch := range []rune(desc) {
				if dx+i < bx+boxW-2 {
					cb.set(dx+i, y, ch, descCol, false)
				}
			}
		}
	}
}

// drawToast paints a transient status message where the hint footer lives.
func (r *renderer) drawToast(cb *Cellbuf, y, W int) {
	th := r.theme
	runes := []rune(r.toast)
	if len(runes) > W-4 {
		runes = append(runes[:W-7], '…')
	}
	x := maxInt(0, (W-len(runes))/2)
	title := " " + string(runes) + " "
	tr := []rune(title)
	for i, ch := range tr {
		col := colorAt(th, i, len(tr), r.flowPhase()).scale(0.98)
		cb.set(x+i, y, ch, col, true)
	}
}
