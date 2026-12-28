package main

import (
	"math"
	"strings"
)

// ---------------------------------------------------------------------------
// Cell buffer: a full-screen grid of runes with truecolour foregrounds.
// ---------------------------------------------------------------------------

type Cell struct {
	ch   rune
	col  RGB
	set  bool
	bold bool
}

type Cellbuf struct {
	W, H  int
	cells []Cell
}

func newCellbuf(w, h int) *Cellbuf {
	c := &Cellbuf{W: w, H: h, cells: make([]Cell, w*h)}
	for i := range c.cells {
		c.cells[i].ch = ' '
	}
	return c
}

func (b *Cellbuf) set(x, y int, ch rune, col RGB, bold bool) {
	if x < 0 || y < 0 || x >= b.W || y >= b.H {
		return
	}
	b.cells[y*b.W+x] = Cell{ch: ch, col: col, set: true, bold: bold}
}

// text draws s at (x,y) and returns the next free column. colFn decides the
// colour of each rune; returning ok=false leaves the cell uncoloured.
func (b *Cellbuf) text(x, y int, s string, colFn func(i int, r rune) (RGB, bool), bold bool) int {
	idx := 0
	for _, r := range s {
		col, ok := RGB{}, true
		if colFn != nil {
			col, ok = colFn(idx, r)
		}
		if ok {
			b.set(x+idx, y, r, col, bold)
		} else if x+idx >= 0 && x+idx < b.W && y >= 0 && y < b.H {
			b.cells[y*b.W+x+idx] = Cell{ch: r}
		}
		idx++
	}
	return x + idx
}

// render serialises the buffer. When raw is true it emits cursor-positioned
// lines for a full-screen repaint; otherwise it emits plain lines ending in \n.
func (b *Cellbuf) render(mode colorMode, raw bool) string {
	var sb strings.Builder
	if raw {
		sb.Grow(b.W * b.H * 3)
		sb.WriteString("\x1b[?2026h")
	}
	for y := 0; y < b.H; y++ {
		if raw {
			sb.WriteString("\x1b[0m\x1b[")
			sb.WriteString(itoa(y + 1))
			sb.WriteString(";1H")
		}
		last := b.W - 1
		if !raw {
			for last >= 0 && b.cells[y*b.W+last].ch == ' ' && !b.cells[y*b.W+last].set {
				last--
			}
		}
		cur := "\x00" // impossible style, forces first SGR
		for x := 0; x <= last; x++ {
			c := b.cells[y*b.W+x]
			ch := c.ch
			if ch == 0 {
				ch = ' '
			}
			style := ""
			if c.set && mode != colorNone {
				style = fgSeq(c.col, mode)
			}
			if c.bold {
				style += "\x1b[1m"
			}
			if style != cur {
				// fully reset before changing style so bold never leaks
				sb.WriteString("\x1b[0m")
				sb.WriteString(style)
				cur = style
			}
			sb.WriteRune(ch)
		}
		if raw {
			continue
		}
		sb.WriteString("\x1b[0m\n")
	}
	if raw {
		sb.WriteString("\x1b[0m\x1b[?2026l")
	}
	return sb.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// ---------------------------------------------------------------------------
// Braille canvas: 2x4 sub-pixels per terminal cell, colour per cell.
// ---------------------------------------------------------------------------

var dotBit = [4][2]byte{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

type BCanvas struct {
	Cols, Rows int
	PW, PH     int // pixel dimensions
	bits       []byte
	col        []RGB
	pri        []byte
}

func newBCanvas(cols, rows int) *BCanvas {
	n := cols * rows
	return &BCanvas{
		Cols: cols, Rows: rows,
		PW: cols * 2, PH: rows * 4,
		bits: make([]byte, n),
		col:  make([]RGB, n),
		pri:  make([]byte, n),
	}
}

// dot plots one pixel with the given colour and layer priority.
func (c *BCanvas) dot(x, y int, col RGB, pri byte) {
	if x < 0 || y < 0 || x >= c.PW || y >= c.PH {
		return
	}
	i := (y/4)*c.Cols + x/2
	if pri > c.pri[i] {
		c.pri[i] = pri
		c.col[i] = col
	}
	c.bits[i] |= dotBit[y%4][x%2]
}

// blob paints a soft disc of radius r at (x,y).
func (c *BCanvas) blob(cx, cy, r float64, col RGB, pri byte) {
	x0 := int(math.Floor(cx - r - 1))
	x1 := int(math.Ceil(cx + r + 1))
	y0 := int(math.Floor(cy - r - 1))
	y1 := int(math.Ceil(cy + r + 1))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			if dx*dx+dy*dy <= r*r {
				c.dot(x, y, col, pri)
			}
		}
	}
}

// line draws a thick line segment using evenly spaced stamps.
func (c *BCanvas) line(x0, y0, x1, y1, thick float64, col RGB, pri byte) {
	dx, dy := x1-x0, y1-y0
	l := math.Hypot(dx, dy)
	r := thick / 2
	if r < 0.5 {
		r = 0.5
	}
	steps := int(math.Ceil(l * 2))
	if steps < 1 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		c.blob(x0+dx*t, y0+dy*t, r, col, pri)
	}
}

// ring paints an anti-aliased circle outline.
func (c *BCanvas) ring(cx, cy, rad, thick float64, colFn func(angle float64) RGB, pri byte) {
	x0 := int(math.Floor(cx - rad - thick - 1))
	x1 := int(math.Ceil(cx + rad + thick + 1))
	y0 := int(math.Floor(cy - rad - thick - 1))
	y1 := int(math.Ceil(cy + rad + thick + 1))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			d := math.Hypot(dx, dy)
			if math.Abs(d-rad) <= thick/2 {
				ang := math.Atan2(dy, dx) // -pi..pi
				c.dot(x, y, colFn(ang), pri)
			}
		}
	}
}

// draw stamps the braille characters into cb at cell offset (ox, oy).
func (c *BCanvas) draw(cb *Cellbuf, ox, oy int) {
	for row := 0; row < c.Rows; row++ {
		for col := 0; col < c.Cols; col++ {
			i := row*c.Cols + col
			if c.bits[i] == 0 {
				continue
			}
			ch := rune(0x2800) + rune(c.bits[i])
			cb.set(ox+col, oy+row, ch, c.col[i], false)
		}
	}
}
