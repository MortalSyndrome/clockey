package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clamp01(f float64) float64 {
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

// mutedCol returns a readable colour for secondary chrome (hints, timezone).
func mutedCol(th *Theme) RGB {
	return lerp(th.Dim, RGB{142, 152, 168}, 0.55)
}

// fmtTimeString builds the HH:MM[:SS] text.
func fmtTimeString(t time.Time, use24, seconds bool) string {
	h := t.Hour()
	if !use24 {
		h %= 12
		if h == 0 {
			h = 12
		}
	}
	if seconds {
		return fmt.Sprintf("%02d:%02d:%02d", h, t.Minute(), t.Second())
	}
	return fmt.Sprintf("%02d:%02d", h, t.Minute())
}

func periodString(t time.Time) string {
	if t.Hour() < 12 {
		return "AM"
	}
	return "PM"
}

// clockRows renders the time in a font and marks which columns belong to the
// colon glyphs so they can pulse independently.
func clockRows(f *Font, s string) (rows [][]rune, isColon []bool, width int) {
	rows = make([][]rune, f.Rows)
	first := true
	for _, r := range s {
		g := f.chars[r]
		if g == nil {
			g = f.chars[' ']
		}
		if g == nil {
			continue
		}
		gw := len([]rune(g[0]))
		if !first {
			if f.Gap > 0 {
				for i := range rows {
					rows[i] = append(rows[i], []rune(strings.Repeat(" ", f.Gap))...)
				}
				isColon = append(isColon, make([]bool, f.Gap)...)
			}
		}
		first = false
		for i := 0; i < f.Rows; i++ {
			rows[i] = append(rows[i], []rune(g[i])...)
		}
		for j := 0; j < gw; j++ {
			isColon = append(isColon, r == ':')
		}
	}
	if len(rows) > 0 {
		width = len(rows[0])
	}
	return
}

// colonPulse returns the brightness factor of the colon for smooth breathing.
func colonPulse(t time.Time, enabled bool) float64 {
	if !enabled {
		return 1
	}
	frac := float64(t.Nanosecond()) / 1e9
	p := 0.5 + 0.5*math.Cos(2*math.Pi*frac)
	return 0.34 + 0.66*p
}

// colorAt samples the gradient along a horizontal span.
func colorAt(th *Theme, x, width int, flow float64) RGB {
	if width <= 1 {
		return th.SampleCycle(flow)
	}
	return th.SampleCycle(float64(x)/float64(width-1) + flow)
}

// drawGlyphBlock paints pre-rendered font rows with a horizontal gradient.
func drawGlyphBlock(cb *Cellbuf, x0, y0, blockW int, rows [][]rune, isColon []bool, pulse float64, th *Theme, flow float64) {
	for ry, row := range rows {
		for cx, ch := range row {
			if ch == ' ' {
				continue
			}
			col := colorAt(th, cx, blockW, flow)
			if isColon != nil && cx < len(isColon) && isColon[cx] {
				col = col.scale(pulse)
			}
			cb.set(x0+cx, y0+ry, ch, col, false)
		}
	}
}

// drawGradientText draws text centred at x with a gradient across its width.
// When solid is true the whole string uses one sampled colour (safe for RTL).
func drawGradientText(cb *Cellbuf, x, y, width int, s string, th *Theme, flow float64, bright float64, solid bool, bold bool) {
	x = maxInt(x, 0)
	idx := 0
	for _, r := range s {
		var col RGB
		if solid {
			col = th.SampleCycle(0.62 + flow)
		} else if width > 1 {
			col = th.SampleCycle(float64(idx)/float64(width-1) + flow)
		} else {
			col = th.SampleCycle(flow)
		}
		col = col.scale(bright)
		cb.set(x+idx, y, r, col, bold)
		idx++
	}
}

// drawProgressBar paints the day-progress bar with its percentage label.
func drawProgressBar(cb *Cellbuf, x, y, bw int, frac float64, th *Theme, flow float64) {
	frac = clamp01(frac)
	filled := int(math.Round(frac * float64(bw)))
	if filled > bw {
		filled = bw
	}
	for i := 0; i < bw; i++ {
		col := colorAt(th, i, bw, flow)
		if i < filled {
			cb.set(x+i, y, '━', col, false)
		} else {
			cb.set(x+i, y, '─', th.Dim.scale(1.05), false)
		}
	}
	label := fmt.Sprintf("%5.1f%%", frac*100)
	col := th.SampleCycle(clamp01(frac) + flow).scale(0.95)
	for i, r := range []rune(label) {
		cb.set(x+bw+1+i, y, r, col, false)
	}
}

// dayFraction returns how much of the local day has elapsed.
func dayFraction(t time.Time) float64 {
	mid := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	next := mid.Add(24 * time.Hour)
	return clamp01(t.Sub(mid).Seconds() / next.Sub(mid).Seconds())
}

func zoneLabel(t *time.Time, tz *time.Location) string {
	_, off := t.Zone()
	sign := "+"
	if off < 0 {
		sign = "-"
		off = -off
	}
	h := off / 3600
	m := (off % 3600) / 60
	name := tz.String()
	if name == "Local" {
		name = "Local time"
	}
	return fmt.Sprintf("%s · UTC%s%02d:%02d", name, sign, h, m)
}

// ---------------------------------------------------------------------------
// Renderer
// ---------------------------------------------------------------------------

type renderer struct {
	opt     *Options
	theme   *Theme
	tz      *time.Location
	elapsed time.Duration
	hints   bool
	help    bool
	toast   string
}

func (r *renderer) flowPhase() float64 {
	if r.opt == nil || !r.opt.Flow {
		return 0
	}
	return math.Mod(r.elapsed.Seconds()/20.0, 2.0)
}

// frame renders a complete screen of size W x H.
func (r *renderer) frame(now time.Time, W, H int) *Cellbuf {
	cb := newCellbuf(W, H)
	if W < 20 || H < 5 {
		msg := "clockey: terminal too small"
		x := maxInt(0, (W-len([]rune(msg)))/2)
		for i, ch := range []rune(msg) {
			if x+i < W {
				cb.set(x+i, H/2, ch, r.theme.Sample(0.5), false)
			}
		}
		return cb
	}
	t := now.In(r.tz)
	flow := r.flowPhase()
	if r.help {
		r.drawHelp(cb, t, flow)
		return cb
	}
	hintsRow := r.hints && H >= 9
	availH := H
	if hintsRow {
		availH--
	}
	switch r.opt.View {
	case "analog":
		if !r.drawAnalogView(cb, t, W, availH, flow) {
			r.drawDigitalView(cb, t, W, availH, flow)
		}
	case "hybrid":
		if !r.drawHybridView(cb, t, W, availH, flow) {
			if !r.drawAnalogView(cb, t, W, availH, flow) {
				r.drawDigitalView(cb, t, W, availH, flow)
			}
		}
	default:
		r.drawDigitalView(cb, t, W, availH, flow)
	}
	if hintsRow {
		if r.toast != "" {
			r.drawToast(cb, H-1, W)
		} else {
			r.drawHints(cb, H-1, W)
		}
	}
	return cb
}

func (r *renderer) drawDigitalView(cb *Cellbuf, t time.Time, W, availH int, flow float64) {
	opt := r.opt
	th := r.theme
	timeStr := fmtTimeString(t, opt.Hour24, opt.Seconds)
	sample := sampleTimeString(opt.Hour24, opt.Seconds)

	showDate := opt.Date
	showBar := opt.Bar
	if availH < 9 {
		showBar = false
	}
	if availH < 7 {
		showDate = false
	}

	var f *Font
	var rows [][]rune
	var isColon []bool
	var blockW, clockH, reserved int
	for {
		reserved = 0
		if showDate {
			reserved += 2
		}
		if showBar {
			reserved += 2
		}
		f = pickFont(opt.Font, maxInt(10, W-2), maxInt(1, availH-reserved), sample, opt.Shrink)
		rows, isColon, blockW = clockRows(f, timeStr)
		clockH = len(rows)
		if clockH+reserved <= availH {
			break
		}
		if showBar {
			showBar = false
			continue
		}
		if showDate {
			showDate = false
			continue
		}
		break
	}

	blockH := clockH
	if showDate {
		blockH += 2
	}
	if showBar {
		blockH += 2
	}
	top := 0
	if availH > blockH {
		top = (availH - blockH) / 2
	}

	if blockW > W {
		// Extremely narrow terminal: plain gradient text instead of glyphs.
		r.drawPlainTime(cb, t, W, availH, flow)
		return
	}

	x0 := (W - blockW) / 2
	pulse := colonPulse(t, opt.Blink)
	drawGlyphBlock(cb, x0, top, blockW, rows, isColon, pulse, th, flow)

	y := top + clockH
	if showDate {
		y += 2
		r.drawDateLine(cb, t, y, W, flow, false)
	}
	if showBar {
		y += 2
		bw := 30
		if W < 52 {
			bw = maxInt(8, W-18)
		}
		total := bw + 7
		bx := maxInt(0, (W-total)/2)
		drawProgressBar(cb, bx, y, bw, dayFraction(t), th, flow)
	}
}

func (r *renderer) drawPlainTime(cb *Cellbuf, t time.Time, W, availH int, flow float64) {
	timeStr := fmtTimeString(t, r.opt.Hour24, r.opt.Seconds)
	dateStr := r.dateString(t, false)
	lines := []struct {
		s    string
		bold bool
	}{{timeStr, true}}
	if r.opt.Date {
		lines = append(lines, struct {
			s    string
			bold bool
		}{dateStr, false})
	}
	top := maxInt(0, (availH-len(lines)*2+1)/2)
	for i, ln := range lines {
		w := len([]rune(ln.s))
		x := maxInt(0, (W-w)/2)
		drawGradientText(cb, x, top+i*2, w, ln.s, r.theme, flow, 1, false, ln.bold)
	}
}

// dateString returns the date line, with AM/PM appended for 12-hour clocks.
// alwaysPeriod forces the period even when the time readout shows it itself.
func (r *renderer) dateString(t time.Time, periodInTime bool) string {
	s := formatDate(t, r.opt.Locale, r.opt.DateFmt)
	if !r.opt.Hour24 && !periodInTime {
		s += "  ·  " + periodString(t)
	}
	return s
}

func (r *renderer) drawDateLine(cb *Cellbuf, t time.Time, y, W int, flow float64, periodInTime bool) {
	th := r.theme
	s := r.dateString(t, periodInTime)
	runes := []rune(s)
	x := maxInt(0, (W-len(runes))/2)
	drawGradientText(cb, x, y, len(runes), s, th, flow, 0.94, r.opt.Locale == "fa", false)
}

// drawInfoLine draws "time · date" for the analog view. It returns false when
// even the time alone cannot fit.
func (r *renderer) drawInfoLine(cb *Cellbuf, t time.Time, y, W int, flow float64) {
	th := r.theme
	timePart := fmtTimeString(t, r.opt.Hour24, r.opt.Seconds)
	if !r.opt.Hour24 {
		timePart += " " + periodString(t)
	}
	sep := "  ·  "
	datePart := ""
	if r.opt.Date {
		datePart = formatDate(t, r.opt.Locale, r.opt.DateFmt)
	}
	full := timePart
	if datePart != "" {
		full = timePart + sep + datePart
	}
	fullRunes := []rune(full)
	if len(fullRunes) > W-2 {
		// Try time only.
		full = timePart
		datePart = ""
		fullRunes = []rune(full)
		if len(fullRunes) > W-2 {
			return
		}
	}
	x := maxInt(0, (W-len(fullRunes))/2)
	tp := []rune(timePart)
	sp := []rune(sep)
	dp := []rune(datePart)
	total := len(fullRunes)
	i := 0
	for k, ch := range tp {
		col := colorAt(th, k, total, flow)
		cb.set(x+i, y, ch, col, true)
		i++
	}
	if len(dp) > 0 {
		for k, ch := range sp {
			col := colorAt(th, len(tp)+k, total, flow).scale(0.8)
			cb.set(x+i, y, ch, col, false)
			i++
		}
		if r.opt.Locale == "fa" {
			col := th.SampleCycle(0.62 + flow).scale(0.92)
			for _, ch := range dp {
				cb.set(x+i, y, ch, col, false)
				i++
			}
		} else {
			for k, ch := range dp {
				col := colorAt(th, len(tp)+len(sp)+k, total, flow).scale(0.92)
				cb.set(x+i, y, ch, col, false)
				i++
			}
		}
	}
}

func (r *renderer) drawAnalogView(cb *Cellbuf, t time.Time, W, availH int, flow float64) bool {
	th := r.theme
	showInfo := true // the time readout is always useful under the dial
	showBar := r.opt.Bar
	reserve := 0
	if showInfo {
		reserve += 2
	}
	if showBar {
		reserve += 2
	}
	dialRows := minInt(availH-reserve, minInt((W-2)/2, 18))
	if dialRows < 7 {
		// Try without the bar, then without the info line.
		if showBar {
			showBar = false
			reserve -= 2
			dialRows = minInt(availH-reserve, minInt((W-2)/2, 18))
		}
		if dialRows < 7 && showInfo {
			showInfo = false
			reserve -= 2
			dialRows = minInt(availH-reserve, minInt((W-2)/2, 18))
		}
		if dialRows < 7 {
			return false
		}
	}
	blockH := dialRows
	if showInfo {
		blockH += 2
	}
	if showBar {
		blockH += 2
	}
	top := maxInt(0, (availH-blockH)/2)
	dialCols := dialRows * 2
	x0 := maxInt(0, (W-dialCols)/2)
	cv := drawAnalog(dialCols, dialRows, t, th, flow)
	cv.draw(cb, x0, top)

	y := top + dialRows
	if showInfo {
		y += 1
		r.drawInfoLine(cb, t, y, W, flow)
	}
	if showBar {
		y += 2
		bw := 30
		if W < 52 {
			bw = maxInt(8, W-18)
		}
		total := bw + 7
		bx := maxInt(0, (W-total)/2)
		drawProgressBar(cb, bx, y, bw, dayFraction(t), th, flow)
	}
	return true
}

func (r *renderer) drawHybridView(cb *Cellbuf, t time.Time, W, availH int, flow float64) bool {
	opt := r.opt
	th := r.theme

	// Right-hand info panel.
	lcd := fonts["lcd"]
	timeStr := fmtTimeString(t, opt.Hour24, opt.Seconds)
	timeRows, timeColon, timeW := clockRows(lcd, timeStr)
	showDate := opt.Date
	dateStr := ""
	var dateRunes []rune
	if showDate {
		dateStr = r.dateString(t, false)
		dateRunes = []rune(dateStr)
	}
	tzStr := zoneLabel(&t, r.tz)
	zoneRunes := []rune(tzStr)

	panelW := maxInt(timeW, len(dateRunes))
	panelW = maxInt(panelW, len(zoneRunes))
	panelW = maxInt(panelW, 33)

	gap := 3
	maxDialRows := minInt(availH, 18)
	maxDialRows = minInt(maxDialRows, (W-2-gap-panelW)/2)
	if maxDialRows < 8 || availH < 11 {
		return false
	}
	dialRows := maxDialRows
	dialCols := dialRows * 2
	panelH := 9 // time (5) + gap + bar + gap + timezone
	if showDate {
		panelH += 2
	}

	blockH := maxInt(dialRows, panelH)
	top := maxInt(0, (availH-blockH)/2)
	totalW := dialCols + gap + panelW
	x0 := maxInt(0, (W-totalW)/2)
	dialY := top + (blockH-dialRows)/2
	panelX := x0 + dialCols + gap
	panelY := top + (blockH-panelH)/2

	cv := drawAnalog(dialCols, dialRows, t, th, flow)
	cv.draw(cb, x0, dialY)

	// Big LCD time in the panel.
	px := panelX + (panelW-timeW)/2
	pulse := colonPulse(t, opt.Blink)
	drawGlyphBlock(cb, px, panelY, timeW, timeRows, timeColon, pulse, th, flow)

	row := panelY + 6
	if showDate {
		dx := panelX + maxInt(0, (panelW-len(dateRunes))/2)
		drawGradientText(cb, dx, row, len(dateRunes), dateStr, th, flow, 0.94, opt.Locale == "fa", false)
		row += 2
	}

	// Day progress bar.
	bw := minInt(30, panelW-7)
	if bw < 6 {
		bw = 6
	}
	bx := panelX + (panelW-(bw+7))/2
	drawProgressBar(cb, bx, row, bw, dayFraction(t), th, flow)
	row += 2

	// Timezone footnote.
	zx := panelX + maxInt(0, (panelW-len(zoneRunes))/2)
	mc := mutedCol(th)
	for i, ch := range zoneRunes {
		cb.set(zx+i, row, ch, mc, false)
	}
	return true
}
