# Showcase

Visual samples of the Pi Cinematic TUI sidecar for readmes, docs, and release notes.

## Assets

| File                   | Description                                                                |
| ---------------------- | -------------------------------------------------------------------------- |
| `images/dashboard.png` | Three agents with plasma background (typical `/agents` cinematic view)     |
| `images/mixed.png`     | Running, failed, and completed agents                                      |
| `images/idle.png`      | Plasma background only (no active agents)                                  |
| `raw/*.ansi`           | Raw ANSI terminal output (reproducible, diff-friendly)                     |
| `html/*.html`          | HTML previews generated from ANSI via [aha](https://github.com/theZiz/aha) |

## Regenerate

```bash
./showcase/capture.sh
```

Requires Go, `aha`, and Chromium (or Google Chrome) for PNG export.

Environment overrides:

```bash
SHOWCASE_WIDTH=120 SHOWCASE_HEIGHT=32 SHOWCASE_FRAME=60 ./showcase/capture.sh
```

## Preview a scenario in the terminal

```bash
go run ./cmd/showcase -scenario dashboard | less -R
go run ./cmd/showcase -list
```
