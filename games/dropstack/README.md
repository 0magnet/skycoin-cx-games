# Dropstack

A falling-block puzzle. Pieces of four cells fall into a board of 10 by 20
cells. Move and turn them, and fill whole rows to clear them. A clear of 1,
2, 3 or 4 rows scores 100, 300, 500 or 800 times the level. The game gets
faster every 10 rows, and ends when a new piece has no room.

Keys: left and right move, down is a soft drop, up or X turns right, Z turns
left, SPACE drops the piece at once, P pauses, and SPACE or ENTER starts a
new game after a game over. In the browser, click the game first.

## Credit

This follows the CXtris of corpusc in
[skycoin/cx-games](https://github.com/skycoin/cx-games/tree/main/CXtris)
(2021, with Zerin Tursic and asahi3g). The original used the 2DFWork
framework and a menu. Dropstack is written new, to run alone in current CX,
and none of its code or art is from the original.

## What it has

- seven pieces from a shuffled bag, so each one comes once in seven
- a preview of the next piece, and a shadow where the piece will land
- turns that step aside at a wall
- score, level and rows

The mouse controls and the debris and speed menu of the original are not
ported.

## Run

From this folder, with a cx built with the `cxfx` tag:

`cx --enable=graphics main.cx game.cx draw.cx bitmapfont/bitmapfont.cx bitmapfont/glyphs.cx`

or in the playground under Games.
