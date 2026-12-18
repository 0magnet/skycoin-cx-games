#!/bin/sh
# Copies the games into a checkout of skycoin-cx-playground, as
# examples/games/<game>, without the READMEs.
set -e
[ $# -eq 1 ] || { echo "usage: $0 <skycoin-cx-playground checkout>" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
for game in "$root"/games/*/; do
	name=$(basename "$game")
	mkdir -p "$1/examples/games/$name"
	(cd "$game" && find . -type f ! -name README.md) | while read -r f; do
		mkdir -p "$1/examples/games/$name/$(dirname "$f")"
		cp "$game/$f" "$1/examples/games/$name/$f"
	done
done
