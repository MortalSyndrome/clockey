# clockey

**A gorgeous terminal clock — a deluxe drop-in replacement for `tty-clock`.**

[![CI](https://github.com/MortalSyndrome/clockey/actions/workflows/ci.yml/badge.svg)](https://github.com/MortalSyndrome/clockey/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/MortalSyndrome/clockey?color=00BBF9&label=release)](https://github.com/MortalSyndrome/clockey/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go 1.18+](https://img.shields.io/badge/go-1.18%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platform: Linux](https://img.shields.io/badge/platform-Linux-lightgrey)](README.md#installation)

`clockey` is a single, dependency-free Go binary that turns your terminal into a
living piece of art: truecolour gradient digits, five hand-crafted digit fonts,
three clock views (including a braille-drawn analog face), sixteen themes, a
smooth glowing colon, a day-progress bar, and an optional Persian/Jalali
calendar. One tiny binary, zero runtime dependencies, instant startup.

![clockey — neon theme, shadow font](docs/screenshots/digital-neon.png)

| | |
|:-:|:-:|
| ![aurora / block](docs/screenshots/digital-aurora-block.png) | ![firouzeh / Persian date](docs/screenshots/digital-firouzeh-fa.png) |
| **aurora** theme · **block** font | **firouzeh** theme · Persian (Jalali) date |
| ![analog / neon](docs/screenshots/analog-neon.png) | ![hybrid / cyberpunk](docs/screenshots/hybrid-cyberpunk.png) |
| **analog** view · neon theme | **hybrid** view · cyberpunk theme |
| ![keyboard shortcuts overlay](docs/screenshots/help.png) | |

> Screenshots were rendered from real `clockey --print` frames
> (see [Creating screenshots](#creating-screenshots) to make your own).

---

## Highlights

- **16 curated themes** — `neon`, `aurora`, `sunset`, `ocean`, `matrix`,
  `cyberpunk`, `vapor`, `candy`, `dracula`, `nord`, `gruvbox`, `gold`, `ice`,
  `firouzeh` (Persian turquoise & gold), `sakura`, `mono`. Every theme is a
  multi-stop gradient, not a flat colour.
- **5 digit fonts** — `shadow` (classic ANSI-shadow blocks), `block` (chunky
  pixel blocks), `rounded` (thin rounded lines), `lcd` (retro 7-segment) and
  `mini` (3-row clock for tiny terminals). Unknown sizes are handled by
  automatic font shrinking so the clock *always* fits.
- **3 views** — `digital`, `analog` (braille-rendered clock face with gradient
  ring, minute ticks, hour markers and a sweeping second hand) and `hybrid`
  (analog face beside an LCD info panel with date, day progress and timezone).
- **True beauty in any terminal** — 24-bit colour with automatic fallback to
  256-colour, 16-colour or no colour; respects `NO_COLOR`; works over SSH,
  tmux and in every modern terminal; uses synchronized output to avoid tearing.
- **Alive but calm** — smoothly "breathing" colon (1 Hz glow), flowing gradient
  mode, sweeping analog second hand, live day-progress bar.
- **Thoughtful details** — day-progress bar with percentage, 12/24-hour clock,
  IANA timezones (`--tz Asia/Tehran`), free-form date layouts, English and
  Persian (Solar Hijri / Jalali) dates with Persian digits, a subtle key-hint
  footer that adapts to narrow windows, a status toast on every change, and a
  polished shortcuts overlay.
- **Friendly CLI** — single-frame `--print` mode for scripts, `--at` to freeze
  the clock at any moment, `--demo` to auto-cycle themes, shell-friendly
  exit codes and clear error messages.
- **Zero dependencies** — pure Go standard library; builds with Go 1.18+ into
  one small binary for `amd64`, `arm64`, `armv7` and `386`.

---

## Installation

`clockey` is a single binary for Linux. Pick whichever method you like —
they all end with a `clockey` command on your `PATH`.

### A. One-line installer — any Linux distro (recommended)

Works on Arch, Ubuntu, Debian, Fedora, openSUSE, Alpine, Void, Gentoo, NixOS,
Raspberry Pi OS and any other Linux distribution. It detects your CPU
architecture, downloads the latest prebuilt binary from
[GitHub Releases](https://github.com/MortalSyndrome/clockey/releases/latest),
verifies its SHA-256 checksum and installs it to `~/.local/bin`:

```sh
curl -fsSL https://raw.githubusercontent.com/MortalSyndrome/clockey/main/scripts/install.sh | sh
```

Then open a new terminal (or `export PATH="$HOME/.local/bin:$PATH"`) and run
`clockey`. The installer only needs `curl` or `wget` — available on virtually
every distro out of the box.

Customise it with environment variables:

```sh
# install a specific version
curl -fsSL https://raw.githubusercontent.com/MortalSyndrome/clockey/main/scripts/install.sh | CLOCKEY_VERSION=v1.0.0 sh

# install somewhere else
curl -fsSL https://raw.githubusercontent.com/MortalSyndrome/clockey/main/scripts/install.sh | CLOCKEY_INSTALL_DIR="$HOME/bin" sh
```

The script lives in [`scripts/install.sh`](scripts/install.sh) if you want to
read it before piping it to `sh`:

```sh
curl -fsSL -O https://raw.githubusercontent.com/MortalSyndrome/clockey/main/scripts/install.sh
less install.sh && sh install.sh
```

### B. `go install` (any distro with Go 1.18+)

```sh
go install github.com/MortalSyndrome/clockey@latest
```

The binary is written to `$(go env GOBIN)` (or `$(go env GOPATH)/bin`). Make
sure that directory is in your `PATH`:

```sh
export PATH="$(go env GOPATH)/bin:$PATH"   # add to ~/.bashrc / ~/.zshrc / config.fish
clockey --version
```

### C. Build from source (all Linux distros)

You only need **Go 1.18+**, **git** (optional if you download the archive
instead) and **make** (optional). Install them with your distribution's
package manager:

| Distribution | Install build tools |
|---|---|
| Arch Linux, Manjaro, EndeavourOS, CachyOS, Garuda | `sudo pacman -S --needed git make go` |
| Ubuntu 22.04+, Debian 12/13, Linux Mint, Pop!_OS, elementary OS, Zorin, Kali, Parrot | `sudo apt update && sudo apt install -y git make golang-go` |
| Fedora, RHEL 9+, Rocky Linux, AlmaLinux, CentOS Stream, Amazon Linux 2023 | `sudo dnf install -y git make golang` |
| openSUSE Leap / Tumbleweed, SLES | `sudo zypper install -y git make go` |
| Alpine Linux | `sudo apk add --no-cache git make go` |
| Void Linux | `sudo xbps-install -Sy git make go` |
| Gentoo / Funtoo | `sudo emerge --ask dev-vcs/git dev-lang/go` |
| Solus | `sudo eopkg install -y git make golang` |
| NixOS | `nix-shell -p go git gnumake` (run the build commands inside the shell), or use option A |
| Raspberry Pi OS (32-bit or 64-bit) | `sudo apt install -y git make golang-go` (same as Debian) |

> Any other distribution (Slackware, Clear Linux, …): install Go 1.18+,
> `git` and `make` with your package manager, or simply use option A / D.
> Because Go 1.18 is enough, the packaged `golang-go` on Ubuntu 22.04 and
> Debian 12 works out of the box.

Then clone, build and install:

```sh
git clone https://github.com/MortalSyndrome/clockey.git
cd clockey

make build          # builds ./clockey

./install.sh        # installs to ~/.local/bin/clockey (no sudo needed)
# or system-wide:
sudo make install   # installs /usr/local/bin/clockey
```

Prefer not to use `make`? Two commands are all it takes:

```sh
go build -trimpath -ldflags "-s -w" -o clockey .
install -Dm755 clockey ~/.local/bin/clockey
```

### D. Manual download of a prebuilt binary

Grab an asset from the [latest release](https://github.com/MortalSyndrome/clockey/releases/latest):

| CPU architecture | Asset | Typical devices |
|---|---|---|
| x86_64 | `clockey-linux-amd64` | desktops, laptops, servers |
| ARM64 (aarch64) | `clockey-linux-arm64` | Raspberry Pi 4/5 (64-bit), ARM servers, Apple Silicon Linux VMs |
| ARMv7 (armhf) | `clockey-linux-armv7` | Raspberry Pi 2/3 (32-bit), older ARM boards |
| x86 (32-bit) | `clockey-linux-386` | legacy 32-bit PCs |

Each asset has a matching `.sha256` file, and all checksums are collected in
`checksums.txt`. Example for x86_64:

```sh
VERSION=1.0.0
BASE="https://github.com/MortalSyndrome/clockey/releases/download/v${VERSION}"

curl -fLO "${BASE}/clockey-linux-amd64"
curl -fLO "${BASE}/clockey-linux-amd64.sha256"
sha256sum -c clockey-linux-amd64.sha256

install -Dm755 clockey-linux-amd64 "$HOME/.local/bin/clockey"
```

(With `wget` use `wget -qO-` / `wget` instead of `curl -fLO`. To always get the
newest release, replace `${BASE}` with
`https://github.com/MortalSyndrome/clockey/releases/latest/download`.)

### Verify

```sh
clockey --version        # clockey 1.0.0
clockey --list-themes    # see the 16 themes with colour swatches
clockey                  # enjoy 🎉
```

### Uninstall

```sh
rm -f ~/.local/bin/clockey          # option A, B or C (user install)
sudo rm -f /usr/local/bin/clockey   # if you installed system-wide
# from a cloned repo:  sudo make uninstall  /  make uninstall
```

`clockey` writes no configuration or cache files, so removing the binary is
the whole job.

### Troubleshooting

- **`clockey: command not found`** — the install directory is not on your
  `PATH`. Add `export PATH="$HOME/.local/bin:$PATH"` to `~/.bashrc`,
  `~/.zshrc` or `~/.config/fish/config.fish`, then reopen the terminal.
- **Colours look washed out** — your terminal is probably reporting a limited
  colour profile. Try `clockey --color truecolor` (or `256`). See
  [Terminal notes](#terminal-notes).
- **Symbols look broken** — install a font with good Unicode coverage such as
  JetBrains Mono Nerd Font, Iosevka, Hack or DejaVu Sans Mono.
- **`permission denied` with `make install`** — use `./install.sh` (user
  install) or `sudo make install`.
- **Old 32-bit Raspberry Pi shows `Exec format error`** — install the `armv7`
  asset; the one-line installer picks it automatically.
- **Windows / macOS** — not supported natively (the terminal layer uses Linux
  termios). On Windows, use WSL2 with any of the Linux methods above.

---

## Usage

```
clockey [flags]
```

### Look & feel

| Flag | Description | Default |
|---|---|---|
| `--theme NAME` | Colour theme (`random` picks one) | `neon` |
| `--font NAME` | Digit font | `shadow` |
| `--view NAME` | `digital`, `analog` or `hybrid` | `digital` |
| `--color MODE` | `auto`, `truecolor`, `256`, `16` or `none` | `auto` |

### Time & date

| Flag | Description | Default |
|---|---|---|
| `--24h` / `--12h` | Clock format (or `--hour24=false`) | 24-hour |
| `--seconds` | Show seconds (`--seconds=false` hides them) | `true` |
| `--date` | Show the date line (`--date=false` hides it) | `true` |
| `--date-format FMT` | Go time layout, e.g. `"Mon 02 Jan"` | `Monday, 02 January 2006` |
| `--locale LANG` | `en` or `fa` (Persian/Jalali date) | `en` |
| `--tz ZONE` | IANA timezone, e.g. `Asia/Tehran` | local time |

### Motion & chrome

| Flag | Description | Default |
|---|---|---|
| `--blink` | Smoothly glowing colon | `true` |
| `--flow` | Slowly flowing gradient | `false` |
| `--bar` | Day-progress bar with percentage | `true` |
| `--hints` | Key-hint footer (interactive mode only) | `true` |
| `--shrink` | Shrink to a smaller font if needed | `true` |
| `--demo` | Cycle themes automatically | `false` |
| `--demo-every DUR` | Theme rotation interval | `4s` |

### Scripting & inspection

| Flag | Description |
|---|---|
| `--print` | Print one frame to stdout and exit (no alternate screen) |
| `--width N`, `--height N` | Virtual terminal size for `--print` (defaults to 80×24, or the real TTY size) |
| `--at "TIME"` | Freeze the clock, e.g. `"2026-12-28 20:01:00"` or `"20:01:00"` |
| `--list-themes` | List themes with truecolour swatches |
| `--list-fonts` | Preview all digit fonts |
| `--list-views` | Describe the three views |
| `--version`, `-h`, `--help` | Version / help |

### Examples

```sh
clockey                                             # the classic neon digital clock
clockey --theme aurora --font block                 # chunky pixel blocks in aurora colours
clockey --view analog --theme sunset --tz Asia/Tehran
clockey --view hybrid --theme cyberpunk --flow      # analog face + LCD info panel
clockey --theme firouzeh --locale fa                # Persian date: دوشنبه ۷ دی ۱۴۰۵
clockey --12h --seconds=false                       # 12-hour clock with AM/PM, no seconds
clockey --demo --demo-every 5s                      # automatic theme show

# One-shot frames (great for README demos, MOTD, status scripts, lockscreens):
clockey --print --width 100 --height 30 --theme gold --at "2026-12-28 20:01:00"
clockey --print --color none --view hybrid | less   # even without colour it reads well
```

Example one-shot output with colour turned off:

```
   ██████╗   ██████╗      ██████╗   ██╗    ██████╗  ███████╗
   ╚════██╗ ██╔═████╗ ██ ██╔═████╗ ███║ ██ ╚════██╗ ██╔════╝
    █████╔╝ ██║██╔██║ ██ ██║██╔██║ ╚██║ ██  █████╔╝ ███████╗
   ██╔═══╝  ████╔╝██║    ████╔╝██║  ██║     ╚═══██╗ ╚════██║
   ███████╗ ╚██████╔╝ ██ ╚██████╔╝  ██║ ██ ██████╔╝ ███████║
   ╚══════╝  ╚═════╝  ██  ╚═════╝   ╚═╝ ██ ╚═════╝  ╚══════╝

                    Monday, 28 December 2026

             ━━━━━━━━━━━━━━━━━━━━━━━━━─────  83.4%
```

---

## Themes

Run `clockey --list-themes` to see live swatches. Each theme defines a gradient
made of 3–4 colour stops plus tuned muted/highlight colours.

| Theme | Vibe | Gradient |
|---|---|---|
| `neon` | electric cyan to hot magenta | `#00F5D4 → #00BBF9 → #7B5CFF → #F15BB5` |
| `aurora` | northern lights over snow | `#00FFA3 → #00C2FF → #7A5CFF → #FF5EA8` |
| `sunset` | warm dusk on the horizon | `#FFD166 → #FF8E3C → #FF4D6D → #B5179E` |
| `ocean` | deep sea blues and foam | `#A1FFCE → #00C6FF → #0072FF → #4361EE` |
| `matrix` | green rain in the terminal | `#9BFF6B → #00FF41 → #00C46A → #007A3D` |
| `cyberpunk` | magenta and cyan overload | `#FF00A8 → #B026FF → #00F0FF → #00FFC8` |
| `vapor` | dreamy retro-wave pastels | `#FF71CE → #B967FF → #01CDFE → #05FFA1` |
| `candy` | sweet shop gradient | `#FF6FB5 → #FF9A8B → #FFD86F → #7CE0C3` |
| `dracula` | gothic elegance | `#8BE9FD → #BD93F9 → #FF79C6 → #FFB86C` |
| `nord` | calm arctic fjord | `#88C0D0 → #81A1C1 → #B48EAD → #A3BE8C` |
| `gruvbox` | retro warm earth tones | `#FABD2F → #FE8019 → #FB4934 → #CC241D` |
| `gold` | gilded luxury | `#FFF1A8 → #FFD166 → #F5A623 → #C97B00` |
| `ice` | frozen crystal | `#FFFFFF → #9BE8FF → #5B8CFF → #6C5CE7` |
| `firouzeh` | Persian turquoise and gold | `#2DD4BF → #22D3EE → #8BD3FF → #FDE68A` |
| `sakura` | soft pink blossoms | `#FFE5EC → #FFB3C7 → #FF6B9A → #C9184A` |
| `mono` | pure monochrome minimalism | `#FFFFFF → #FFFFFF → #B8C0CC → #8B93A1` |

---

## Fonts

Preview every font from the terminal with `clockey --list-fonts`.

| Font | Height | Description |
|---|---|---|
| `shadow` | 6 rows | Classic ANSI-shadow blocks in the spirit of `tty-clock` |
| `block` | 5 rows | Chunky solid pixel blocks, bold and modern |
| `rounded` | 5 rows | Thin rounded box-drawing lines, elegant and airy |
| `lcd` | 5 rows | Retro seven-segment digital watch with dot colons |
| `mini` | 3 rows | Tiny half-block clock for cramped terminals |

If the chosen font does not fit the current terminal, `clockey` automatically
falls back to the largest font that fits (disable with `--shrink=false`).
Digits can also be toggled live with `f` / `F`.

---

## Views

- **`digital`** — giant gradient digits, optional date line and day-progress bar.
- **`analog`** — braille-rendered clock face: colour-cycling ring, minute ticks,
  hour markers, tapered hour/minute hands and a sweeping second hand, with a
  crisp time/date caption and progress bar underneath.
- **`hybrid`** — analog dial on the left, LCD info panel on the right (time,
  date, day-progress bar, timezone). When the terminal is too narrow for both,
  it gracefully falls back to the analog view and then to plain text.

---

## Keyboard shortcuts

| Key | Action |
|---|---|
| `q`, `Ctrl+C`, `Esc` | Quit (`Esc` closes the help sheet first) |
| `t` / `T`, `→` / `←` | Next / previous theme |
| `r` | Random theme |
| `f` / `F` | Next / previous font |
| `v` / `V` | Next / previous view |
| `s` | Toggle seconds |
| `d` | Toggle date line |
| `b` | Toggle day-progress bar |
| `g` | Toggle colon glow |
| `a` | Toggle flowing gradient |
| `1` / `0` | 12-hour / 24-hour clock |
| `l` | Toggle English / Persian (Jalali) date |
| `z` | Toggle the hint footer |
| `h`, `?` | Toggle the shortcuts overlay |

Every change shows a short toast in the footer confirming what happened
(for example `theme · aurora — northern lights over snow`). When the hint
footer is too wide for the window it automatically drops lower-priority hints
instead of wrapping or overflowing.

---

## Persian / Jalali calendar

Use `--locale fa` (or press `l`) to show today's date in the Solar Hijri
calendar with Persian weekday, month names and Persian numerals:

```
$ clockey --locale fa --at "2026-12-28 20:16:24" --print --color none | tail -4
                            دوشنبه ۷ دی ۱۴۰۵
```

The conversion uses the standard Jalali arithmetic algorithm, covered by unit
tests for known Nowruz dates and modern dates. Persian date text is drawn in a
single sampled theme colour so terminals render the joined script cleanly.

---

## Terminal notes

- **Colour:** `auto` picks 24-bit colour when `COLORTERM=truecolor` / `24bit`,
  or when a truecolour terminal is detected (`kitty`, `ghostty`, `alacritty`,
  `wezterm`, Windows Terminal); otherwise 256-colour or 16-colour. `NO_COLOR`
  disables colour. Force with `--color truecolor|256|16|none`.
- **Dark backgrounds** are assumed for the best look.
- **tmux / SSH:** truecolor needs `set -as terminal-features ',*:RGB'` (tmux
  3.2+); otherwise colours fall back gracefully.
- **Screen safety:** raw mode, alternate screen, hidden cursor, synchronized
  output and full restoration on exit, `SIGINT`, `SIGTERM`, `SIGHUP`, `SIGQUIT`
  or panic. Resizes are picked up on the very next frame.
- **Help overlay & footer** require at least ~84 columns for the full text;
  narrower terminals get progressively compact versions.

---

## Development

```sh
make test      # unit, integration & frame robustness tests
make vet       # go vet
make bench     # frame/rendering benchmarks
make fmt       # gofmt
make build     # single binary with -trimpath -ldflags "-s -w"
```

Contributions are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) for the
workflow, ideas and how releases are cut. Changes are tracked in
[CHANGELOG.md](CHANGELOG.md).

Project layout:

| File | Responsibility |
|---|---|
| `main.go` | CLI parsing, app state, key handling, interactive loop, signals |
| `render.go` | Cell buffer, frame composition, digital/analog/hybrid views |
| `fonts.go` | Font definitions and procedural pixel/block fonts |
| `analog.go` | Braille clock-face renderer (rings, ticks, hands) |
| `canvas.go` | Colour cell buffer + braille sub-pixel canvas |
| `themes.go` | Theme palette, gradients, truecolour/256/16 quantisation |
| `help.go` | Adaptive hint footer, shortcuts overlay, status toast |
| `date.go` | Gregorian → Jalali conversion and locale date formatting |
| `terminal.go` | Raw mode, terminal size, TTY detection |
| `scripts/install.sh` | One-line installer for prebuilt binaries |
| `.github/workflows/` | CI (`ci.yml`) and tagged release pipeline (`release.yml`) |
| `*_test.go` | Tests and benchmarks |

### Creating screenshots

The images under `docs/screenshots/` were generated from real frames:

```sh
clockey --print --color truecolor --width 96 --height 28 \
        --theme neon --at "2026-12-28 20:16:24" > frame.ansi
# render frame.ansi with any ANSI-to-image tool (e.g. aha + wkhtmltoimage,
# or a headless browser), on a dark background with a Nerd Font.
```

---

## Why "clockey"?

`tty-clock`, but sweeter — **clock + key** (as in key lime pie) / a play on
"clocky". Small, bright, and impossible not to like.

## License

[MIT](LICENSE) © 2026 MortalSyndrome

---

## خلاصه به فارسی

**clockey** یک ساعت ترمینالی فوق‌العاده زیبا و حرفه‌ای به‌عنوان جایگزین `tty-clock` است؛ یک فایل اجرایی تکی و بدون هیچ وابستگی، نوشته‌شده با Go.

### نصب روی همه توزیع‌های لینوکس

**۱) نصب یک‌خطی (پیشنهادی — همه توزیع‌ها: Arch، اوبونتو، دبیان، فدورا، openSUSE، Alpine، Void، Gentoo، NixOS، رزبری‌پای و…):**

```sh
curl -fsSL https://raw.githubusercontent.com/MortalSyndrome/clockey/main/scripts/install.sh | sh
```

این اسکریپت خودش معماری سیستم را تشخیص می‌دهد (`amd64`، `arm64`، `armv7`، `386`)، آخرین نسخه آماده را از GitHub Releases دانلود می‌کند، چک‌سام SHA-256 را بررسی می‌کند و در `~/.local/bin/clockey` نصب می‌کند. بعد از باز کردن ترمینال جدید کافی است بنویسی `clockey`.

**۲) با Go (نسخه ۱٫۱۸ به بالا):**

```sh
go install github.com/MortalSyndrome/clockey@latest
```

**۳) ساخت از سورس:** ابتدا `git`، `make` و `go` را نصب کن:

| توزیع | دستور نصب پیش‌نیازها |
|---|---|
| Arch، Manjaro، EndeavourOS | `sudo pacman -S --needed git make go` |
| اوبونتو ۲۲٫۰۴+، دبیان ۱۲/۱۳، Mint، Pop!_OS، Zorin، Kali | `sudo apt update && sudo apt install -y git make golang-go` |
| فدورا، RHEL 9+، Rocky، AlmaLinux، CentOS Stream | `sudo dnf install -y git make golang` |
| openSUSE | `sudo zypper install -y git make go` |
| Alpine | `sudo apk add --no-cache git make go` |
| Void | `sudo xbps-install -Sy git make go` |
| Gentoo | `sudo emerge --ask dev-vcs/git dev-lang/go` |
| Solus | `sudo eopkg install -y git make golang` |
| NixOS | `nix-shell -p go git gnumake` |
| رزبری‌پای OS | مثل دبیان: `sudo apt install -y git make golang-go` |

سپس:

```sh
git clone https://github.com/MortalSyndrome/clockey.git
cd clockey
make build
./install.sh            # نصب کاربری در ~/.local/bin/clockey
# یا نصب سیستمی:
sudo make install       # /usr/local/bin/clockey
```

**۴) دانلود دستی:** از بخش [Releases](https://github.com/MortalSyndrome/clockey/releases/latest) فایل مناسب معماری‌ات (`clockey-linux-amd64`، `arm64`، `armv7` یا `386`) و فایل `.sha256` همراهش را دانلود و در `~/.local/bin` کپی کن.

**حذف:** کافی است فایل `~/.local/bin/clockey` (یا `/usr/local/bin/clockey`) را پاک کنی؛ clockey هیچ فایل تنظیمات یا کشی نمی‌سازد.

### امکانات

- **۱۶ تم رنگی** با گرادیان‌های چندمرحله‌ای: `neon`، `aurora`، `sunset`، `ocean`، `matrix`، `cyberpunk`، `vapor`، `candy`، `dracula`، `nord`، `gruvbox`، `gold`، `ice`، `firouzeh` (فیروزه‌ای و طلایی ایرانی)، `sakura` و `mono`.
- **۵ فونت رقمی**: `shadow` (کلاسیک شبیه tty-clock)، `block` (بلوکی درشت)، `rounded` (خطوط نازک گرد)، `lcd` (نمایشگر هفت‌سگمنتی) و `mini` (سه‌خطی برای ترمینال‌های کوچک). اگر فونت انتخابی جا نشود، خودکار فونت کوچک‌تر انتخاب می‌شود.
- **۳ نما**: `digital` (رقم‌های بزرگ گرادیانی)، `analog` (ساعت عقربه‌ای با نقطه‌چین بریل، حلقه رنگین‌کمانی، عقربه ثانیه‌شمار روان) و `hybrid` (صفحه عقربه‌ای در کنار پنل LCD با تاریخ، نوار پیشرفت روز و منطقه زمانی).
- **جزئیات**: درخشش نرم دونقطه، نوار پیشرفت روز با درصد، گرادیان روان (`--flow`)، پشتیبانی از ۱۲/۲۴ ساعته، منطقه زمانی دلخواه (`--tz Asia/Tehran`)، تاریخ شمسی با اعداد فارسی (`--locale fa`)، راهنمای میانبرهای کیبورد با `h`، نوار راهنمای پایین صفحه که با عرض ترمینال خودش را تطبیق می‌دهد و پیام وضعیت (toast) هنگام هر تغییر.
- **کیفیت حرفه‌ای**: رنگ ۲۴بیتی با بازگشت خودکار به 256/16 رنگ، احترام به `NO_COLOR`، خروج تمیز و بازگردانی ترمینال در همه شرایط، پشتیبانی از تغییر اندازه پنجره، تست‌های واحد و بنچمارک، CI و انتشار خودکار نسخه‌ها برای چهار معماری.

### نمونه‌ها

```sh
clockey --theme aurora --font block
clockey --view analog --theme sunset --tz Asia/Tehran
clockey --view hybrid --theme cyberpunk --flow
clockey --theme firouzeh --locale fa
clockey --print --width 100 --height 30 --theme gold --at "2026-12-28 20:01:00"
```

داخل برنامه با `h` راهنمای کلیدها را ببینید؛ `q` خروج، `t`/`T` تغییر تم، `f`/`F` تغییر فونت، `v`/`V` تغییر نما، `s` ثانیه‌ها، `b` نوار پیشرفت، `d` تاریخ، `g` درخشش دونقطه، `a` گرادیان روان، `1`/`0` بین ۱۲ و ۲۴ ساعته، `l` تاریخ فارسی/انگلیسی، `z` نوار راهنما و `r` تم تصادفی.

> برای بهترین جلوه، از ترمینال با پشتیبانی رنگ ۲۴بیتی (مثل kitty، Ghostty، Alacritty، WezTerm) و پس‌زمینه تیره استفاده کنید. مجوز پروژه MIT است.
