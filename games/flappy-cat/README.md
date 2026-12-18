# Flappy Cat

A flappy-bird style game. Flap the cat between the pipes, every pipe you pass
is a point, and a pipe, the ground or the top of the field ends the game.

Keys: SPACE or the up arrow flaps, and starts a new game after a game over
(ENTER too). In the browser, click the game first.

## Credit

Flappy Cat was written by atang152 (git author galah4d), per the README of
[skycoin/cx-games](https://github.com/skycoin/cx-games/tree/main/flappy-cat).

## What changed from the original

- current CX: `sys/` imports, the glfw handle API, `global` statements and a
  fixed timestep from `glfw.GetTime`
- the original sprite sheet showed a cat from another artist's work, so the
  cat here is new art, two frames with the wings up and down, drawn by
  `tools/spritegen` (`go run ./tools/spritegen <png>`), and the clouds and
  the zombie sheet are not used
- the pipes, the ground and the sky are plain shapes
- the `phx` and `graphical3d` packages, the unused `Window` type and the
  vector code are gone, since the game used one plane of them
- the score and the messages are drawn with `bitmapfont`
- the game waits for the first flap, counts a score, and no longer resets by
  calling the constructor in the middle of an update

## Run

From this folder, with a cx built with the `cxfx` tag:

`cx --enable=graphics main.cx game.cx draw.cx bitmapfont/bitmapfont.cx bitmapfont/glyphs.cx`

or in the playground under Games.
