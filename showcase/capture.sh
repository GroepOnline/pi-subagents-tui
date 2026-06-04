#!/usr/bin/env bash
# Generate showcase assets from static TUI renders.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

RAW_DIR="$ROOT/showcase/raw"
HTML_DIR="$ROOT/showcase/html"
IMG_DIR="$ROOT/showcase/images"
mkdir -p "$RAW_DIR" "$HTML_DIR" "$IMG_DIR"

WIDTH="${SHOWCASE_WIDTH:-100}"
HEIGHT="${SHOWCASE_HEIGHT:-28}"
FRAME="${SHOWCASE_FRAME:-48}"

if ! command -v aha >/dev/null 2>&1; then
	echo "aha is required (apt install aha)" >&2
	exit 1
fi

CHROME=""
for c in chromium google-chrome chromium-browser; do
	if command -v "$c" >/dev/null 2>&1; then
		CHROME="$c"
		break
	fi
done

scenarios=(dashboard mixed idle)

for scenario in "${scenarios[@]}"; do
	echo "Rendering $scenario…"
	go run ./cmd/showcase \
		-scenario "$scenario" \
		-width "$WIDTH" \
		-height "$HEIGHT" \
		-frame "$FRAME" \
		>"$RAW_DIR/${scenario}.ansi"

	body=$(aha --black <"$RAW_DIR/${scenario}.ansi")
	cat >"$HTML_DIR/${scenario}.html" <<EOF
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8"/>
<title>Pi Cinematic TUI — ${scenario}</title>
<style>
  body { background: #050508; margin: 20px; }
  .term {
    display: inline-block;
    padding: 12px 14px;
    border: 1px solid #2a2a40;
    border-radius: 8px;
    box-shadow: 0 12px 40px rgba(0,0,0,0.55);
  }
  .term pre {
    margin: 0;
    font: 13px/1.2 ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    white-space: pre;
  }
</style>
</head>
<body>
<div class="term">${body}</div>
</body>
</html>
EOF

	if [[ -n "$CHROME" ]]; then
		"$CHROME" \
			--headless=new \
			--disable-gpu \
			--hide-scrollbars \
			--window-size=1024,640 \
			--screenshot="$IMG_DIR/${scenario}.png" \
			"file://$HTML_DIR/${scenario}.html"
	else
		echo "No Chromium found; skipped PNG for $scenario (ANSI + HTML still generated)" >&2
	fi
done

echo "Done. Assets in showcase/{raw,html,images}/"
