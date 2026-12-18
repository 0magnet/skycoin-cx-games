#!/bin/sh
# Copies each library of libs/ into the games that have a folder of its name,
# since the playground loads one folder for a game.
set -e
root=$(cd "$(dirname "$0")/.." && pwd)
for lib in "$root"/libs/*/; do
	name=$(basename "$lib")
	for dest in "$root"/games/*/"$name"; do
		[ -d "$dest" ] && cp "$lib"/*.cx "$dest"/
	done
done
