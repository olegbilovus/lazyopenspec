#!/usr/bin/env bash
# Builds lazyopenspec, prepares demo repos (web-app + linked worktree
# web-app-auth + api-service), launches simulated agents, records
# demo/demo.tape with VHS, and compresses docs/media/demo.gif.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
work="$repo/dist/demo-work"
raw_gif="$repo/dist/demo-raw.gif"
out_gif="$repo/docs/media/demo.gif"

rm -rf "$work"
mkdir -p "$work"

sim1=""
sim2=""
live=""
cleanup() {
	[ -n "$live" ] && kill "$live" 2>/dev/null || true
	[ -n "$sim1" ] && kill "$sim1" 2>/dev/null || true
	[ -n "$sim2" ] && kill "$sim2" 2>/dev/null || true
	wait 2>/dev/null || true
	rm -rf "$work"
}
trap cleanup EXIT INT TERM

cd "$repo"
echo "Building lazyopenspec into $work..."
go build -trimpath -o "$work/lazyopenspec" .
export PATH="$work:$PATH"

echo "Preparing demo repos (web-app, linked worktree web-app-auth, api-service)..."
"$repo/scripts/demo-setup.sh" "$work"

echo "Starting simulated agent swarms (web-app & api-service)..."
SKIP_INIT=1 NO_COMMIT=1 AGENTS=2 MIN_DELAY_DS=10 MAX_DELAY_DS=20 "$repo/scripts/swarm-sim.sh" "$work/web-app" >/dev/null 2>&1 &
sim1=$!
SKIP_INIT=1 AGENTS=1 MIN_DELAY_DS=10 MAX_DELAY_DS=20 "$repo/scripts/swarm-sim.sh" "$work/api-service" >/dev/null 2>&1 &
sim2=$!
sleep 1

"$repo/scripts/demo-setup.sh" --live-edits "$work" >/dev/null 2>&1 &
live=$!

echo "Recording demo/demo.tape with VHS..."
vhs demo/demo.tape

echo "Compressing $raw_gif -> $out_gif..."
ffmpeg -y -i "$raw_gif" \
	-filter_complex "fps=12,tpad=stop_mode=clone:stop_duration=2,split[a][b];[a]palettegen=max_colors=64:stats_mode=diff[p];[b][p]paletteuse=dither=none:diff_mode=rectangle" \
	"$out_gif"

echo "Done! Updated docs/media/demo.gif and docs/media/demo.png"
