#!/usr/bin/env bash
# Regenerate the README demo assets (hero GIF + step screenshots) with vhs.
#
# Requires: go, vhs (github.com/charmbracelet/vhs), ttyd, ffmpeg, and a
# Chromium-based browser (set ROD_BROWSER_BIN to point at one, or put a
# `chromium`/`google-chrome` on your PATH).
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

for dep in vhs ttyd ffmpeg; do
  if ! command -v "$dep" >/dev/null 2>&1; then
    echo "error: $dep is required but not found on PATH" >&2
    exit 1
  fi
done

# Let go-rod find the browser it will drive.
if [[ -z "${ROD_BROWSER_BIN:-}" ]]; then
  ROD_BROWSER_BIN="$(command -v chromium || command -v google-chrome-stable \
    || command -v google-chrome || command -v chromium-browser || true)"
fi
if [[ -z "$ROD_BROWSER_BIN" ]]; then
  echo "error: no Chromium-based browser found; set ROD_BROWSER_BIN" >&2
  exit 1
fi
export ROD_BROWSER_BIN

BIN="$repo_root/loader/billskills"

echo "==> building loader"
(cd loader && go build -o billskills .)

# A fixed, friendly path keeps the review screen (which shows the absolute
# project directory) looking clean in the screenshots.
demo_dir="/tmp/billskills-demo"
rm -rf "$demo_dir"
mkdir -p "$demo_dir"
trap 'rm -rf "$demo_dir"' EXIT

render() {
  local tape="$1"
  echo "==> vhs $tape (browser: $ROD_BROWSER_BIN)"
  (cd "$demo_dir" && PATH="$(dirname "$BIN"):$PATH" vhs "$repo_root/docs/$tape" -q)
}

render hero.tape
render flow.tape

echo "==> optimizing hero.gif"
ffmpeg -y -loglevel error -i "$demo_dir/hero.gif" \
  -filter_complex "fps=24,scale=800:-1:flags=lanczos,split[s0][s1];[s0]palettegen=max_colors=256[p];[s1][p]paletteuse=dither=sierra2_4a" \
  -loop 0 "$demo_dir/hero-opt.gif"

mkdir -p docs
cp "$demo_dir/hero-opt.gif" docs/hero.gif
for f in skills agents confirm done; do
  cp "$demo_dir/$f.png" "docs/$f.png"
done

echo "done: docs/hero.gif docs/{skills,agents,confirm,done}.png"
