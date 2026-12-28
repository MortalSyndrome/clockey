package main

import (
	"math"
	"time"
)

// analogGeometry derives a square braille canvas for an analog dial.
// cols and rows are in terminal cells; 2x4 sub-pixels make a square pixel
// when cols == 2*rows.
func analogGeometry(maxCols, maxRows int) (cols, rows int) {
	rows = maxRows
	cols = rows * 2
	if cols > maxCols {
		cols = maxCols
		rows = cols / 2
	}
	if rows < 6 {
		rows = 6
	}
	if cols < 12 {
		cols = 12
	}
	return cols, rows
}

// drawAnalog renders an analog clock face into a braille canvas.
// flow is the gradient phase (in turns).
func drawAnalog(cols, rows int, t time.Time, th *Theme, flow float64) *BCanvas {
	cv := newBCanvas(cols, rows)
	cx := float64(cv.PW-1) / 2
	cy := float64(cv.PH-1) / 2
	R := math.Min(float64(cv.PW), float64(cv.PH))/2 - 1.0

	white := RGB{255, 255, 255}

	// Outer ring with a seamless looping gradient.
	cv.ring(cx, cy, R-0.5, 1.7, func(a float64) RGB {
		tt := (a + math.Pi) / (2 * math.Pi)
		return th.SampleCycle(tt + flow)
	}, 1)

	// Inner hairline ring, subtle and dim.
	if R >= 16 {
		cv.ring(cx, cy, R*0.86, 0.9, func(a float64) RGB {
			tt := (a + math.Pi) / (2 * math.Pi)
			return th.SampleCycle(tt + flow).scale(0.38)
		}, 1)
	}

	// Minute ticks and hour markers.
	for i := 0; i < 60; i++ {
		ang := float64(i)/60*2*math.Pi - math.Pi/2
		sin, cos := math.Sin(ang), math.Cos(ang)
		tt := float64(i)/60 + flow
		if i%5 == 0 {
			col := th.SampleCycle(tt)
			pri := byte(3)
			r0 := R * 0.80
			if i == 0 {
				col = lerp(th.Hot, white, 0.35)
				pri = 4
				r0 = R * 0.74
			}
			thick := 1.9
			if i%15 == 0 {
				thick = 2.4
				r0 = R * 0.72
			}
			x0, y0 := cx+cos*r0, cy+sin*r0
			x1, y1 := cx+cos*(R-2.2), cy+sin*(R-2.2)
			cv.line(x0, y0, x1, y1, thick, col, pri)
		} else if R >= 20 {
			col := th.Dim.scale(1.35)
			x0, y0 := cx+cos*(R*0.925), cy+sin*(R*0.925)
			x1, y1 := cx+cos*(R-2.4), cy+sin*(R-2.4)
			cv.line(x0, y0, x1, y1, 0.95, col, 2)
		}
	}

	// Time fractions with a sweeping second hand.
	ns := float64(t.Nanosecond()) / 1e9
	sec := float64(t.Second()) + ns
	min := float64(t.Minute()) + sec/60
	hr := float64(t.Hour()%12) + min/60

	drawHand := func(frac, length, thick float64, col RGB, pri byte) {
		ang := frac*2*math.Pi - math.Pi/2
		x1 := cx + math.Cos(ang)*length
		y1 := cy + math.Sin(ang)*length
		cv.line(cx, cy, x1, y1, thick, col, pri)
	}

	// Hour hand: shortest and thickest.
	drawHand(hr/12, R*0.50, math.Max(2.0, R*0.095), lerp(th.Sample(0.70), white, 0.55), 5)
	// Minute hand.
	drawHand(min/60, R*0.76, math.Max(1.6, R*0.07), lerp(th.Sample(0.35), white, 0.55), 6)
	// Second hand with a counterweight tail.
	secFrac := sec / 60
	secAng := secFrac*2*math.Pi - math.Pi/2
	secCol := th.Hot
	{
		xt := cx + math.Cos(secAng)*R*0.88
		yt := cy + math.Sin(secAng)*R*0.88
		xb := cx - math.Cos(secAng)*R*0.22
		yb := cy - math.Sin(secAng)*R*0.22
		cv.line(xb, yb, xt, yt, 1.15, secCol, 7)
	}

	// Hub.
	cv.blob(cx, cy, math.Max(1.8, R*0.075), secCol, 8)
	cv.blob(cx, cy, math.Max(0.85, R*0.032), white, 9)

	return cv
}
