package main

import (
	"strings"
	"testing"
	"time"
)

func testApp(t testing.TB, mod func(*Options)) *App {
	t.Helper()
	opt := &Options{
		Theme: "neon", Font: "shadow", View: "digital", Color: "truecolor",
		Hour24: true, Seconds: true, Blink: true, Bar: true, Date: true,
		Hints: false, Shrink: true, Locale: "en", TZ: "UTC",
	}
	if mod != nil {
		mod(opt)
	}
	a, err := newApp(opt)
	if err != nil {
		t.Fatalf("newApp: %v", err)
	}
	return a
}

func TestJalaliConversion(t *testing.T) {
	cases := []struct {
		gy, gm, gd int
		jy, jm, jd int
	}{
		{2024, 3, 20, 1403, 1, 1},
		{2025, 3, 21, 1404, 1, 1},
		{2026, 3, 21, 1405, 1, 1},
		{2026, 12, 28, 1405, 10, 7},
		{2000, 1, 1, 1378, 10, 11},
	}
	for _, c := range cases {
		jy, jm, jd := gregorianToJalali(c.gy, c.gm, c.gd)
		if jy != c.jy || jm != c.jm || jd != c.jd {
			t.Errorf("gregorianToJalali(%d-%d-%d) = %d-%d-%d, want %d-%d-%d",
				c.gy, c.gm, c.gd, jy, jm, jd, c.jy, c.jm, c.jd)
		}
	}
}

func TestPersianDate(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Tehran")
	ts := time.Date(2026, 12, 28, 20, 0, 0, 0, loc)
	got := formatDate(ts, "fa", "")
	want := "دوشنبه ۷ دی ۱۴۰۵"
	if got != want {
		t.Errorf("Persian date = %q, want %q", got, want)
	}
	if en := formatDate(ts, "en", ""); en != "Monday, 28 December 2026" {
		t.Errorf("English date = %q", en)
	}
}

func TestFrameNeverPanics(t *testing.T) {
	ts := time.Date(2026, 12, 28, 20, 16, 24, 500000000, time.UTC)
	sizes := [][2]int{{20, 5}, {24, 8}, {30, 10}, {40, 12}, {60, 16}, {80, 24}, {120, 34}, {200, 50}}
	for _, view := range views {
		for _, font := range fontOrder {
			for _, size := range sizes {
				for _, mod := range []func(*Options){
					nil,
					func(o *Options) { o.Hour24 = false },
					func(o *Options) { o.Seconds = false },
					func(o *Options) { o.Locale = "fa" },
					func(o *Options) { o.Blink = false; o.Flow = true },
					func(o *Options) { o.Bar = false; o.Date = false },
				} {
					a := testApp(t, func(o *Options) {
						o.View, o.Font = view, font
						if mod != nil {
							mod(o)
						}
					})
					a.help = font == "shadow" && view == "digital" && size[0] == 80
					buf := a.renderer().frame(ts, size[0], size[1])
					if len(buf.cells) != size[0]*size[1] {
						t.Fatalf("bad cell count for %dx%d", size[0], size[1])
					}
					out := buf.render(colorTrue, false)
					if out == "" {
						t.Fatalf("empty output for view=%s font=%s size=%v", view, font, size)
					}
				}
			}
		}
	}
}

func TestClockOutputContent(t *testing.T) {
	ts := time.Date(2026, 12, 28, 20, 16, 24, 0, time.UTC)
	a := testApp(t, nil)
	text := stripANSI(a.renderer().frame(ts, 90, 28).render(colorTrue, false))
	if !strings.Contains(text, "Monday, 28 December 2026") {
		t.Errorf("digital frame missing date:\n%s", text)
	}
	if !strings.Contains(text, "84.5%") {
		t.Errorf("digital frame missing day percentage:\n%s", text)
	}
}

func TestParseAt(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	got, err := parseAt("15:04:05", time.UTC, now)
	if err != nil || got.Hour() != 15 || got.Day() != 28 {
		t.Fatalf("parseAt time = %v, %v", got, err)
	}
	got, err = parseAt("2026-12-28 20:01:00", time.UTC, now)
	if err != nil || got.Hour() != 20 || got.Minute() != 1 {
		t.Fatalf("parseAt datetime = %v, %v", got, err)
	}
	if _, err := parseAt("nope", time.UTC, now); err == nil {
		t.Fatal("expected error for bad time")
	}
}

func TestColorQuantisation(t *testing.T) {
	if got := to256(RGB{0, 0, 0}); got != 16 {
		t.Errorf("black -> %d, want 16", got)
	}
	if got := to256(RGB{255, 255, 255}); got != 231 {
		t.Errorf("white -> %d, want 231", got)
	}
	if got := to16(RGB{255, 0, 0}); got != 9 {
		t.Errorf("red -> %d, want 9", got)
	}
	if got := to16(RGB{10, 10, 10}); got != 0 {
		t.Errorf("black -> %d, want 0", got)
	}
}

func BenchmarkFrameDigital(b *testing.B) {
	a := testApp(b, nil)
	r := a.renderer()
	ts := time.Date(2026, 12, 28, 20, 16, 24, 500000000, time.UTC)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf := r.frame(ts, 120, 40)
		_ = buf.render(colorTrue, true)
	}
}

func BenchmarkFrameAnalog(b *testing.B) {
	a := testApp(b, func(o *Options) { o.View = "analog" })
	r := a.renderer()
	ts := time.Date(2026, 12, 28, 20, 16, 24, 500000000, time.UTC)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf := r.frame(ts, 120, 40)
		_ = buf.render(colorTrue, true)
	}
}

func BenchmarkFrameHybrid(b *testing.B) {
	a := testApp(b, func(o *Options) { o.View = "hybrid"; o.Flow = true })
	r := a.renderer()
	ts := time.Date(2026, 12, 28, 20, 16, 24, 500000000, time.UTC)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf := r.frame(ts, 120, 40)
		_ = buf.render(colorTrue, true)
	}
}

func stripANSI(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			i = j + 1
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}
