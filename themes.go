package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// RGB is a 24-bit colour.
type RGB struct{ R, G, B uint8 }

func hex(s string) RGB {
	s = strings.TrimPrefix(s, "#")
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return RGB{255, 255, 255}
	}
	return RGB{uint8(v >> 16), uint8(v >> 8), uint8(v)}
}

func (c RGB) hex() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

func lerp(a, b RGB, t float64) RGB {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return RGB{
		uint8(math.Round(float64(a.R) + (float64(b.R)-float64(a.R))*t)),
		uint8(math.Round(float64(a.G) + (float64(b.G)-float64(a.G))*t)),
		uint8(math.Round(float64(a.B) + (float64(b.B)-float64(a.B))*t)),
	}
}

// scale multiplies the brightness of a colour.
func (c RGB) scale(f float64) RGB {
	if f < 0 {
		f = 0
	}
	if f > 1.4 {
		f = 1.4
	}
	r := func(v uint8) uint8 {
		x := float64(v) * f
		if x > 255 {
			x = 255
		}
		return uint8(math.Round(x))
	}
	return RGB{r(c.R), r(c.G), r(c.B)}
}

// Theme is a named gradient palette.
type Theme struct {
	Name  string
	Desc  string
	Stops []RGB
	Dim   RGB // muted colour for secondary text
	Hot   RGB // accent for the second hand / highlights
}

// Sample returns the theme colour at position t in [0,1].
func (th *Theme) Sample(t float64) RGB {
	if len(th.Stops) == 0 {
		return RGB{255, 255, 255}
	}
	if t <= 0 {
		return th.Stops[0]
	}
	if t >= 1 {
		return th.Stops[len(th.Stops)-1]
	}
	x := t * float64(len(th.Stops)-1)
	i := int(x)
	f := x - float64(i)
	if i >= len(th.Stops)-1 {
		return th.Stops[len(th.Stops)-1]
	}
	return lerp(th.Stops[i], th.Stops[i+1], f)
}

// SampleCycle is Sample with a mirror-repeat so loops stay continuous.
func (th *Theme) SampleCycle(t float64) RGB {
	t = math.Mod(t, 2)
	if t < 0 {
		t += 2
	}
	if t > 1 {
		t = 2 - t
	}
	return th.Sample(t)
}

func newTheme(name, desc string, stops []string, dim, hot string) *Theme {
	th := &Theme{Name: name, Desc: desc, Dim: hex(dim)}
	for _, s := range stops {
		th.Stops = append(th.Stops, hex(s))
	}
	if hot != "" {
		th.Hot = hex(hot)
	} else {
		th.Hot = th.Stops[len(th.Stops)-1]
	}
	return th
}

var themeList = []*Theme{
	newTheme("neon", "electric cyan to hot magenta",
		[]string{"#00F5D4", "#00BBF9", "#7B5CFF", "#F15BB5"}, "#3D4A6B", "#FFFFFF"),
	newTheme("aurora", "northern lights over snow",
		[]string{"#00FFA3", "#00C2FF", "#7A5CFF", "#FF5EA8"}, "#3A4C66", "#E9FFFB"),
	newTheme("sunset", "warm dusk on the horizon",
		[]string{"#FFD166", "#FF8E3C", "#FF4D6D", "#B5179E"}, "#5E3A52", "#FFF3C4"),
	newTheme("ocean", "deep sea blues and foam",
		[]string{"#A1FFCE", "#00C6FF", "#0072FF", "#4361EE"}, "#2B4A73", "#E0FBFF"),
	newTheme("matrix", "green rain in the terminal",
		[]string{"#9BFF6B", "#00FF41", "#00C46A", "#007A3D"}, "#1F5F2F", "#EAFFE0"),
	newTheme("cyberpunk", "magenta and cyan overload",
		[]string{"#FF00A8", "#B026FF", "#00F0FF", "#00FFC8"}, "#46336B", "#FFFFFF"),
	newTheme("vapor", "dreamy retro-wave pastels",
		[]string{"#FF71CE", "#B967FF", "#01CDFE", "#05FFA1"}, "#4B3F7A", "#FFF0FB"),
	newTheme("candy", "sweet shop gradient",
		[]string{"#FF6FB5", "#FF9A8B", "#FFD86F", "#7CE0C3"}, "#6B4E63", "#FFF7E6"),
	newTheme("dracula", "gothic elegance, easy on the eyes",
		[]string{"#8BE9FD", "#BD93F9", "#FF79C6", "#FFB86C"}, "#6272A4", "#F8F8F2"),
	newTheme("nord", "calm arctic fjord",
		[]string{"#88C0D0", "#81A1C1", "#B48EAD", "#A3BE8C"}, "#4C566A", "#ECEFF4"),
	newTheme("gruvbox", "retro warm earth tones",
		[]string{"#FABD2F", "#FE8019", "#FB4934", "#CC241D"}, "#7C6F64", "#FBF1C7"),
	newTheme("gold", "gilded luxury",
		[]string{"#FFF1A8", "#FFD166", "#F5A623", "#C97B00"}, "#6E5A26", "#FFFBEA"),
	newTheme("ice", "frozen crystal",
		[]string{"#FFFFFF", "#9BE8FF", "#5B8CFF", "#6C5CE7"}, "#3E5A8A", "#FFFFFF"),
	newTheme("firouzeh", "Persian turquoise and gold",
		[]string{"#2DD4BF", "#22D3EE", "#8BD3FF", "#FDE68A"}, "#2F5D66", "#FFFBEB"),
	newTheme("sakura", "soft pink blossoms",
		[]string{"#FFE5EC", "#FFB3C7", "#FF6B9A", "#C9184A"}, "#6B4558", "#FFF0F5"),
	newTheme("mono", "pure monochrome minimalism",
		[]string{"#FFFFFF", "#FFFFFF", "#B8C0CC", "#8B93A1"}, "#4B5563", "#FFFFFF"),
}

func findTheme(name string) *Theme {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, t := range themeList {
		if t.Name == name {
			return t
		}
	}
	return nil
}

func listThemes() string {
	var b strings.Builder
	b.WriteString("Available themes:\n\n")
	for _, t := range themeList {
		sw := ""
		for i := 0; i < 6; i++ {
			sw += colorBlock(t.Sample(float64(i)/5), "██")
		}
		fmt.Fprintf(&b, "  %-11s %s  %s\n", t.Name, sw, t.Desc)
	}
	return b.String()
}

// colorBlock renders a swatch using truecolor regardless of the clock mode.
func colorBlock(c RGB, s string) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", c.R, c.G, c.B, s)
}

// ---------------------------------------------------------------------------
// Colour output modes
// ---------------------------------------------------------------------------

type colorMode int

const (
	colorNone colorMode = iota
	color16
	color256
	colorTrue
)

func parseColorMode(s string) (colorMode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "none", "off", "no", "0":
		return colorNone, nil
	case "16", "ansi":
		return color16, nil
	case "256", "xterm":
		return color256, nil
	case "true", "truecolor", "24bit", "24-bit", "full":
		return colorTrue, nil
	case "", "auto":
		return detectColorMode(), nil
	}
	return colorNone, fmt.Errorf("unknown colour mode %q (use auto, truecolor, 256, 16 or none)", s)
}

// detectColorMode inspects the environment the way modern CLIs do.
func detectColorMode() colorMode {
	if env("NO_COLOR") != "" {
		return colorNone
	}
	ct := strings.ToLower(env("COLORTERM"))
	if strings.Contains(ct, "truecolor") || strings.Contains(ct, "24bit") {
		return colorTrue
	}
	term := strings.ToLower(env("TERM"))
	if strings.Contains(term, "kitty") || strings.Contains(term, "ghostty") ||
		strings.Contains(term, "alacritty") || strings.Contains(term, "wezterm") ||
		strings.Contains(term, "direct") || env("WT_SESSION") != "" ||
		env("KITTY_WINDOW_ID") != "" || env("GHOSTTY_RESOURCES_DIR") != "" {
		return colorTrue
	}
	if strings.Contains(term, "256color") {
		return color256
	}
	if term == "" || term == "dumb" {
		return color16
	}
	return color16
}

var (
	cache256 = map[RGB]uint8{}
	pal16    = []RGB{
		{0, 0, 0}, {128, 0, 0}, {0, 128, 0}, {128, 128, 0},
		{0, 0, 128}, {128, 0, 128}, {0, 128, 128}, {192, 192, 192},
		{128, 128, 128}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
		{0, 0, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
	}
)

func dist2(a, b RGB) int {
	dr := int(a.R) - int(b.R)
	dg := int(a.G) - int(b.G)
	db := int(a.B) - int(b.B)
	return dr*dr + dg*dg + db*db
}

// to256 maps a colour onto the xterm 256-colour palette using the 6x6x6 cube
// plus the grey ramp. This matches what terminals actually display closely.
func to256(c RGB) uint8 {
	if v, ok := cache256[c]; ok {
		return v
	}
	levels := [6]int{0, 95, 135, 175, 215, 255}
	best, bestD := 16, 1<<30
	for r := 0; r < 6; r++ {
		for g := 0; g < 6; g++ {
			for b := 0; b < 6; b++ {
				p := RGB{uint8(levels[r]), uint8(levels[g]), uint8(levels[b])}
				// weight green higher, as humans are most sensitive to it
				d := 3*dist2(p, c) + func() int {
					dg := int(p.G) - int(c.G)
					return dg * dg
				}()
				if d < bestD {
					bestD, best = d, 16+36*r+6*g+b
				}
			}
		}
	}
	for i := 0; i < 24; i++ {
		v := uint8(8 + i*10)
		p := RGB{v, v, v}
		d := 3 * dist2(p, c)
		if d < bestD {
			bestD, best = d, 232+i
		}
	}
	cache256[c] = uint8(best)
	return uint8(best)
}

func to16(c RGB) int {
	best, bestD := 0, 1<<30
	for i, p := range pal16 {
		d := dist2(p, c)
		if d < bestD {
			bestD, best = d, i
		}
	}
	return best
}

// fgSeq returns the SGR sequence for a foreground colour in the given mode.
func fgSeq(c RGB, mode colorMode) string {
	switch mode {
	case colorTrue:
		return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c.R, c.G, c.B)
	case color256:
		return fmt.Sprintf("\x1b[38;5;%dm", to256(c))
	case color16:
		n := to16(c)
		if n < 8 {
			return fmt.Sprintf("\x1b[%dm", 30+n)
		}
		return fmt.Sprintf("\x1b[%dm", 90+n-8)
	}
	return ""
}
