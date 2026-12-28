package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// version is overridden at build time via -ldflags "-X main.version=...".
var version = "1.0.0"

var views = []string{"digital", "analog", "hybrid"}

// Options holds the user-facing configuration.
type Options struct {
	Theme      string
	Font       string
	View       string
	Color      string
	Hour24     bool
	Seconds    bool
	Blink      bool
	Flow       bool
	Bar        bool
	Date       bool
	Hints      bool
	Shrink     bool
	Locale     string
	TZ         string
	DateFmt    string
	Demo       bool
	DemoEvery  time.Duration
	Print      bool
	At         string
	Width      int
	Height     int
	ListThemes bool
	ListFonts  bool
	ListViews  bool
	Version    bool
}

const usageText = `clockey — a gorgeous terminal clock

USAGE
  clockey [flags]

LOOK & FEEL
  --theme NAME       colour theme (default "neon")      see --list-themes
  --font NAME        digit font (default "shadow")      see --list-fonts
  --view NAME        digital | analog | hybrid          see --list-views
  --color MODE       auto | truecolor | 256 | 16 | none (default "auto")

TIME
  --24h / --12h      clock format, or --hour24=false    (default 24h)
  --seconds          show seconds                       (default true)
  --date             show the date line                 (default true)
  --date-format FMT  Go time layout for the date        (default "Monday, 02 January 2006")
  --locale LANG      en | fa (fa shows the Persian/Jalali date)  (default en)
  --tz ZONE          IANA timezone, e.g. Asia/Tehran     (default local)

MOTION & CHROME
  --blink            smooth glowing colon               (default true)
  --flow             slowly flowing gradient            (default false)
  --bar              day-progress bar                   (default true)
  --hints            key hints footer (interactive only)(default true)
  --shrink           shrink font to fit, if needed      (default true)
  --demo             cycle themes automatically
  --demo-every DUR   theme rotation interval            (default 4s)

OTHER
  --print            print a single frame and exit
  --width N          virtual width for --print          (default 80)
  --height N         virtual height for --print         (default 24)
  --at "TIME"        freeze the clock (e.g. "2026-12-28 20:01:00")
  --list-themes      list themes with colour swatches
  --list-fonts       preview every digit font
  --list-views       describe the three views
  --version          print version
  -h, --help         show this help

KEYS (interactive)
  q / Esc   quit           t / T       next / previous theme
  r         random theme   f / F       next / previous font
  v / V     next / previous view
  s         seconds        d           date        b   progress bar
  g         colon glow     a           gradient flow
  1 / 0     12h / 24h      l           English / Persian date
  z         toggle the hint footer
  h         toggle this shortcut sheet
  ← / →     previous / next theme

EXAMPLES
  clockey
  clockey --theme aurora --font block --view digital
  clockey --view analog --theme sunset --tz Asia/Tehran
  clockey --view hybrid --theme cyberpunk --flow
  clockey --print --theme firouzeh --view hybrid --width 100 --height 30 --at "2026-12-28 20:01:00"
`

func parseOptions(args []string) (*Options, bool, error) {
	opt := &Options{}
	fs := flag.NewFlagSet("clockey", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}

	var twelve, help bool
	fs.StringVar(&opt.Theme, "theme", "neon", "")
	fs.StringVar(&opt.Font, "font", "shadow", "")
	fs.StringVar(&opt.View, "view", "digital", "")
	fs.StringVar(&opt.Color, "color", "auto", "")
	fs.BoolVar(&opt.Hour24, "24h", true, "")
	fs.BoolVar(&opt.Hour24, "hour24", true, "")
	fs.BoolVar(&twelve, "12h", false, "")
	fs.BoolVar(&opt.Seconds, "seconds", true, "")
	fs.BoolVar(&opt.Blink, "blink", true, "")
	fs.BoolVar(&opt.Flow, "flow", false, "")
	fs.BoolVar(&opt.Bar, "bar", true, "")
	fs.BoolVar(&opt.Date, "date", true, "")
	fs.BoolVar(&opt.Hints, "hints", true, "")
	fs.BoolVar(&opt.Shrink, "shrink", true, "")
	fs.StringVar(&opt.Locale, "locale", "en", "")
	fs.StringVar(&opt.TZ, "tz", "", "")
	fs.StringVar(&opt.DateFmt, "date-format", "", "")
	fs.BoolVar(&opt.Demo, "demo", false, "")
	fs.DurationVar(&opt.DemoEvery, "demo-every", 4*time.Second, "")
	fs.BoolVar(&opt.Print, "print", false, "")
	fs.StringVar(&opt.At, "at", "", "")
	fs.IntVar(&opt.Width, "width", 0, "")
	fs.IntVar(&opt.Height, "height", 0, "")
	fs.BoolVar(&opt.ListThemes, "list-themes", false, "")
	fs.BoolVar(&opt.ListFonts, "list-fonts", false, "")
	fs.BoolVar(&opt.ListViews, "list-views", false, "")
	fs.BoolVar(&opt.Version, "version", false, "")
	fs.BoolVar(&help, "help", false, "")
	fs.BoolVar(&help, "h", false, "")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return opt, true, nil
		}
		return opt, false, err
	}
	if help {
		return opt, true, nil
	}
	if twelve {
		opt.Hour24 = false
	}
	if fs.NArg() > 0 {
		return opt, false, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	// In single-frame print mode the hint footer is off unless asked for.
	hintsSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "hints" {
			hintsSet = true
		}
	})
	if opt.Print && !hintsSet {
		opt.Hints = false
	}
	return opt, false, nil
}

func parseAt(s string, loc *time.Location, now time.Time) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02 15:04", "15:04:05", "15:04",
	}
	for _, l := range layouts {
		if t, err := time.ParseInLocation(l, s, loc); err == nil {
			if l == "15:04:05" || l == "15:04" {
				t = time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, loc)
			}
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse --at %q (try \"2026-12-28 20:01:00\")", s)
}

func normalizeLocale(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "en", "english":
		return "en", nil
	case "fa", "persian", "farsi", "فارسی":
		return "fa", nil
	}
	return "", fmt.Errorf("unknown locale %q (use en or fa)", s)
}

func normalizeView(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, v := range views {
		if s == v {
			return v, nil
		}
	}
	if s == "both" || s == "split" {
		return "hybrid", nil
	}
	return "", fmt.Errorf("unknown view %q (use digital, analog or hybrid)", s)
}

func listViews() string {
	return `Available views:

  digital   Giant gradient digits with date line and day-progress bar.

  analog    Braille-rendered clock face with colour-coded ring, hour markers
            and sweeping second hand, plus a neat time/date caption.

  hybrid    Analog face beside an LCD-style info panel: time, date,
            day progress and timezone. Stacks gracefully in tight spaces.
`
}

// ---------------------------------------------------------------------------
// App state
// ---------------------------------------------------------------------------

type App struct {
	opt       Options
	themeIdx  int
	fontIdx   int
	viewIdx   int
	tz        *time.Location
	color     colorMode
	start     time.Time
	help      bool
	demoAcc   time.Duration
	fixedTime *time.Time
	rand      *rand.Rand
	toast     string
	toastAt   time.Time
}

func newApp(opt *Options) (*App, error) {
	a := &App{opt: *opt, rand: rand.New(rand.NewSource(time.Now().UnixNano()))}

	thName := strings.ToLower(strings.TrimSpace(a.opt.Theme))
	if thName == "random" {
		a.themeIdx = a.rand.Intn(len(themeList))
	} else {
		idx := -1
		for i, t := range themeList {
			if t.Name == thName {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, fmt.Errorf("unknown theme %q (see clockey --list-themes)", a.opt.Theme)
		}
		a.themeIdx = idx
	}
	a.opt.Theme = themeList[a.themeIdx].Name

	fontName := strings.ToLower(strings.TrimSpace(a.opt.Font))
	a.fontIdx = -1
	for i, n := range fontOrder {
		if n == fontName {
			a.fontIdx = i
			break
		}
	}
	if a.fontIdx < 0 {
		return nil, fmt.Errorf("unknown font %q (see clockey --list-fonts)", a.opt.Font)
	}
	a.opt.Font = fontOrder[a.fontIdx]

	view, err := normalizeView(a.opt.View)
	if err != nil {
		return nil, err
	}
	a.opt.View = view
	for i, v := range views {
		if v == view {
			a.viewIdx = i
		}
	}

	locale, err := normalizeLocale(a.opt.Locale)
	if err != nil {
		return nil, err
	}
	a.opt.Locale = locale

	mode, err := parseColorMode(a.opt.Color)
	if err != nil {
		return nil, err
	}
	a.color = mode

	if strings.TrimSpace(a.opt.TZ) != "" {
		loc, err := time.LoadLocation(a.opt.TZ)
		if err != nil {
			return nil, fmt.Errorf("unknown timezone %q (use an IANA name like Asia/Tehran)", a.opt.TZ)
		}
		a.tz = loc
	} else {
		a.tz = time.Local
	}

	if a.opt.At != "" {
		t, err := parseAt(a.opt.At, a.tz, time.Now().In(a.tz))
		if err != nil {
			return nil, err
		}
		a.fixedTime = &t
	}
	return a, nil
}

func (a *App) theme() *Theme { return themeList[a.themeIdx] }

func (a *App) now() time.Time {
	if a.fixedTime != nil {
		return *a.fixedTime
	}
	return time.Now()
}

func (a *App) renderer() *renderer {
	r := &renderer{
		opt:     &a.opt,
		theme:   a.theme(),
		tz:      a.tz,
		elapsed: time.Since(a.start),
		hints:   a.opt.Hints,
		help:    a.help,
	}
	if !a.toastAt.IsZero() && !a.help && time.Since(a.toastAt) < 1600*time.Millisecond {
		r.toast = a.toast
	}
	return r
}

// notify shows a short-lived status message in the footer.
func (a *App) notify(msg string) {
	a.toast = msg
	a.toastAt = time.Now()
}

func (a *App) setTheme(idx int) {
	n := len(themeList)
	a.themeIdx = ((idx % n) + n) % n
	a.opt.Theme = themeList[a.themeIdx].Name
	a.demoAcc = 0
	a.notify("theme · " + a.opt.Theme + " — " + a.theme().Desc)
}

func (a *App) setFont(idx int) {
	n := len(fontOrder)
	a.fontIdx = ((idx % n) + n) % n
	a.opt.Font = fontOrder[a.fontIdx]
	a.notify("font · " + a.opt.Font + " — " + fonts[a.opt.Font].Desc)
}

func (a *App) setView(idx int) {
	n := len(views)
	a.viewIdx = ((idx % n) + n) % n
	a.opt.View = views[a.viewIdx]
	a.notify("view · " + a.opt.View)
}

// handleKey applies a key press. It returns false when the app should quit.
func (a *App) handleKey(k string) bool {
	switch k {
	case "q", "Q", "\x03", "\x04":
		return false
	case "esc":
		if a.help {
			a.help = false
		}
	case "h", "?":
		a.help = !a.help
	case "t", "right":
		a.setTheme(a.themeIdx + 1)
	case "T", "left":
		a.setTheme(a.themeIdx - 1)
	case "r":
		if len(themeList) > 1 {
			next := a.rand.Intn(len(themeList) - 1)
			if next >= a.themeIdx {
				next++
			}
			a.setTheme(next)
		}
	case "f":
		a.setFont(a.fontIdx + 1)
	case "F":
		a.setFont(a.fontIdx - 1)
	case "v":
		a.setView(a.viewIdx + 1)
	case "V":
		a.setView(a.viewIdx - 1)
	case "s", "S":
		a.opt.Seconds = !a.opt.Seconds
		a.notify(onOff("seconds", a.opt.Seconds))
	case "d", "D":
		a.opt.Date = !a.opt.Date
		a.notify(onOff("date", a.opt.Date))
	case "b", "B":
		a.opt.Bar = !a.opt.Bar
		a.notify(onOff("progress bar", a.opt.Bar))
	case "g", "G":
		a.opt.Blink = !a.opt.Blink
		a.notify(onOff("colon glow", a.opt.Blink))
	case "a", "A":
		a.opt.Flow = !a.opt.Flow
		a.notify(onOff("gradient flow", a.opt.Flow))
	case "1":
		a.opt.Hour24 = false
		a.notify("12-hour clock")
	case "0":
		a.opt.Hour24 = true
		a.notify("24-hour clock")
	case "l", "L":
		if a.opt.Locale == "fa" {
			a.opt.Locale = "en"
			a.notify("date · English")
		} else {
			a.opt.Locale = "fa"
			a.notify("date · فارسی / Persian")
		}
	case "z", "Z":
		a.opt.Hints = !a.opt.Hints
		if a.opt.Hints {
			a.notify("hint footer · on")
		}
	}
	return true
}

func onOff(name string, on bool) string {
	if on {
		return name + " · on"
	}
	return name + " · off"
}

// handleBytes decodes raw stdin bytes (including a few escape sequences).
func (a *App) handleBytes(buf []byte) bool {
	for i := 0; i < len(buf); {
		b := buf[i]
		if b == 0x1b {
			if i+2 < len(buf) && buf[i+1] == '[' {
				switch buf[i+2] {
				case 'C':
					if !a.handleKey("right") {
						return false
					}
				case 'D':
					if !a.handleKey("left") {
						return false
					}
				case 'A':
					if !a.handleKey("up") {
						return false
					}
				case 'B':
					if !a.handleKey("down") {
						return false
					}
				}
				i += 3
				continue
			}
			if i+1 < len(buf) && buf[i+1] == 'O' && i+2 < len(buf) {
				i += 3
				continue
			}
			if !a.handleKey("esc") {
				return false
			}
			i++
			continue
		}
		if !a.handleKey(string([]byte{b})) {
			return false
		}
		i++
	}
	return true
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	opt, showHelp, err := parseOptions(os.Args[1:])
	if showHelp {
		fmt.Print(usageText)
		return
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "clockey: %v\n\nRun 'clockey --help' for usage.\n", err)
		os.Exit(2)
	}

	switch {
	case opt.Version:
		fmt.Printf("clockey %s\n", version)
		return
	case opt.ListThemes:
		fmt.Print(listThemes())
		return
	case opt.ListFonts:
		fmt.Print(listFonts())
		return
	case opt.ListViews:
		fmt.Print(listViews())
		return
	}

	app, err := newApp(opt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "clockey: %v\n", err)
		os.Exit(2)
	}
	app.start = time.Now()

	if app.opt.Print {
		os.Exit(runPrint(app))
	}
	os.Exit(runInteractive(app))
}

func runPrint(app *App) int {
	W, H := app.opt.Width, app.opt.Height
	if W <= 0 || H <= 0 {
		tw, th, ok := termSize(os.Stdout.Fd())
		if ok && W <= 0 && H <= 0 {
			W, H = tw, th
		}
	}
	if W <= 0 {
		W = 80
	}
	if H <= 0 {
		H = 24
	}
	buf := app.renderer().frame(app.now(), W, H)
	_, err := os.Stdout.WriteString(buf.render(app.color, false))
	if err != nil {
		return 1
	}
	return 0
}

func runInteractive(app *App) int {
	inFd := os.Stdin.Fd()
	outFd := os.Stdout.Fd()
	if !isTTY(inFd) || !isTTY(outFd) {
		fmt.Fprintln(os.Stderr, "clockey: interactive mode needs a TTY (use --print for pipelines)")
		return 1
	}

	raw, err := makeRaw(inFd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "clockey: cannot switch terminal to raw mode: %v\n", err)
		return 1
	}
	cleaned := false
	cleanup := func() {
		if cleaned {
			return
		}
		cleaned = true
		os.Stdout.WriteString("\x1b[0m\x1b[?25h\x1b[?1049l")
		raw.restore()
	}
	defer cleanup()

	// Restore the terminal no matter how we leave, including panics.
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	go func() {
		<-sigs
		cleanup()
		os.Exit(130)
	}()
	defer func() {
		if rec := recover(); rec != nil {
			cleanup()
			panic(rec)
		}
	}()

	os.Stdout.WriteString("\x1b[?1049h\x1b[?25l\x1b[2J\x1b[H")

	keys := make(chan []byte, 32)
	go func() {
		buf := make([]byte, 128)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				chunk := make([]byte, n)
				copy(chunk, buf[:n])
				keys <- chunk
			}
			if err != nil {
				close(keys)
				return
			}
		}
	}()

	draw := func() {
		W, H, ok := termSize(outFd)
		if !ok {
			W, H = 80, 24
		}
		buf := app.renderer().frame(app.now(), W, H)
		os.Stdout.WriteString(buf.render(app.color, true))
	}

	tick := func() time.Duration {
		if app.opt.Blink || app.opt.Flow || app.opt.View != "digital" {
			return 50 * time.Millisecond
		}
		return 250 * time.Millisecond
	}

	draw()
	timer := time.NewTimer(tick())
	defer timer.Stop()
	lastFrame := time.Now()

	for {
		select {
		case chunk, ok := <-keys:
			if !ok {
				return 0
			}
			if !app.handleBytes(chunk) {
				return 0
			}
			draw()
			lastFrame = time.Now()
		case <-timer.C:
			if app.opt.Demo && len(themeList) > 1 {
				app.demoAcc += time.Since(lastFrame)
				if app.demoAcc >= app.opt.DemoEvery {
					app.setTheme(app.themeIdx + 1)
				}
			}
			lastFrame = time.Now()
			draw()
			timer.Reset(tick())
		}
	}
}
