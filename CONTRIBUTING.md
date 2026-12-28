# Contributing to clockey

Thanks for taking a look! Issues, bug reports, theme/font ideas and pull
requests are all welcome.

## Quick start

```sh
git clone https://github.com/MortalSyndrome/clockey.git
cd clockey
go test ./...        # unit + rendering tests
go run .             # run your local build
```

Requirements: Go 1.18+ (developed and CI-tested on 1.18, 1.22 and latest) and a
Unix-like system with termios (Linux is the supported target).

## Development workflow

| Command | What it does |
|---|---|
| `make build` | build `./clockey` with `-trimpath -ldflags "-s -w"` |
| `make test` | run the whole test suite |
| `make vet` | `go vet ./...` |
| `make fmt` | `gofmt -w *.go` |
| `make bench` | frame/rendering benchmarks |
| `./install.sh` | build and install into `~/.local/bin` |

Please make sure `gofmt -l .` prints nothing, `go vet ./...` is clean and
`go test -race ./...` passes before opening a PR.

## Good first contributions

- **New themes** — add a `newTheme(...)` entry in `themes.go` (3–4 colour stops
  that stay readable on dark backgrounds) and document it in `README.md`.
- **New fonts** — add a builder in `fonts.go` and register it in `buildFonts`
  and `fontOrder`. Glyphs must have equal heights and equal row widths per
  glyph; `TestFontIntegrity` and `TestFontsFitClassicTerminal` will check you.
- **Views & refinements** — see `render.go`, `analog.go` and `canvas.go`.
- **Docs / screenshots** — improvements to `README.md` (including the Persian
  section) are very welcome.

## Adding a theme

```go
newTheme("lagoon", "short description of the vibe",
    []string{"#RRGGBB", "#RRGGBB", "#RRGGBB"}, // gradient stops, left → right
    "#445566",                                 // muted colour for hints/footers
    "#FFFFFF"),                                // highlight (second hand, accents)
```

Preview it with `clockey --theme lagoon --list-themes` and
`clockey --print --theme lagoon --width 96 --height 28`.

## Commit style

Short imperative subjects are preferred, optionally prefixed with a type:
`feat: add lagoon theme`, `fix: keep hybrid panel inside narrow terminals`,
`docs: distro install guide`. Keep changes focused; one feature or fix per PR.

## Releasing (maintainers)

1. Update `CHANGELOG.md` and bump `var version` in `main.go`.
2. Commit, then create and push a tag: `git tag -a v1.0.0 -m "v1.0.0" && git push origin v1.0.0`.
3. The `release` workflow builds Linux binaries (`amd64`, `arm64`, `armv7`,
   `386`), writes `.sha256` files and publishes the GitHub Release.
   `scripts/install.sh` automatically picks up the latest release.

## Code of conduct

Be kind, be constructive, assume good faith. Harassment or personal attacks
are not tolerated.
