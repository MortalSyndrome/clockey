# Changelog

All notable changes to `clockey` are documented in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and this project adheres to [Semantic Versioning](https://semver.org/).

## [1.0.0] — 2026-12-28

First public release. 🎉

### Added

- **Three clock views**
  - `digital` — giant gradient digits with date line and day-progress bar.
  - `analog` — braille-rendered clock face with a colour-cycling ring, minute
    ticks, hour markers, tapered hands and a sweeping second hand.
  - `hybrid` — analog dial beside an LCD-style info panel (time, date, day
    progress, timezone) that falls back gracefully on narrow terminals.
- **Sixteen gradient themes** — `neon`, `aurora`, `sunset`, `ocean`, `matrix`,
  `cyberpunk`, `vapor`, `candy`, `dracula`, `nord`, `gruvbox`, `gold`, `ice`,
  `firouzeh`, `sakura`, `mono`; browse them with `--list-themes`.
- **Five digit fonts** — `shadow`, `block`, `rounded`, `lcd`, `mini`, with
  automatic shrink-to-fit when a font does not fit the terminal.
- **Time features** — 12/24-hour clock, optional seconds, animated colon glow,
  flowing gradient mode, day-progress bar with percentage, free-form date
  layouts, IANA timezones (`--tz`), English and Persian (Jalali) dates with
  Persian digits (`--locale fa`).
- **Interactive controls** — theme/font/view cycling, random theme, toggles for
  every visual element, shortcut overlay (`h`), adaptive hint footer, status
  toasts, mouse-free navigation with arrow keys and live resize support.
- **Colour intelligence** — 24-bit colour with xterm-256 and 16-colour
  fallbacks, terminal capability detection, `NO_COLOR` support and a manual
  `--color` override.
- **Scripting mode** — `--print` single-frame output, virtual `--width` /
  `--height`, frozen time via `--at`, `--demo` theme rotation.
- **Robust terminal handling** — raw mode, alternate screen, hidden cursor,
  synchronized output, clean restore on exit/signals/panic.
- **Packaging & automation**
  - `Makefile` (build, install, uninstall, test, vet, fmt, bench, clean).
  - `install.sh` for source installs and `scripts/install.sh` one-liner
    installer for prebuilt binaries with SHA-256 verification.
  - GitHub Actions workflows for CI (tests, vet, gofmt, cross-compile) and
    tagged releases (Linux `amd64`, `arm64`, `armv7`, `386`).
  - Tests for Jalali conversion, palette quantisation, font integrity, frame
    robustness across sizes, and a pseudo-terminal smoke test.
  - README with screenshots and per-distribution installation guides.

[1.0.0]: https://github.com/MortalSyndrome/clockey/releases/tag/v1.0.0
