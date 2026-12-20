#!/usr/bin/env bash
# Rebuild internal/menubar/assets from the source art in assets/hq.
# Keeps aspect ratio and transparency. Uses sips, else ImageMagick.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
src="$root/assets/hq"
out="$root/internal/menubar/assets"

BAR_HEIGHT=18
APP_HEIGHT=256

resize() { # in out height
	if command -v sips >/dev/null 2>&1; then
		sips --resampleHeight "$3" "$1" --out "$2" >/dev/null
	elif command -v magick >/dev/null 2>&1; then
		magick "$1" -resize "x$3" "$2"
	else
		echo "need sips or ImageMagick (magick)" >&2
		exit 1
	fi
}

mkdir -p "$out"

# name:source
for pair in idle:menubar-tomato focus:menubar-play break:menubar-sleep \
	paused:menubar-pause done:menubar-check; do
	name="${pair%%:*}"
	art="$src/${pair##*:}.png"
	resize "$art" "$out/$name.png" "$BAR_HEIGHT"
	resize "$art" "$out/$name@2x.png" "$((BAR_HEIGHT * 2))"
done

resize "$src/app-peek.png" "$out/app-icon.png" "$APP_HEIGHT"
