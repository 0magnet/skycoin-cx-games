# Brick Breaker

SynthCat Brick Breaker. You are SynthCat. Knock the ball of yarn into the
bricks, and do not let it fall past you. Every brick is 10 points, a cleared
wall starts a faster level, and you have 3 lives.

Keys: left and right arrows or A and D move, SPACE launches the ball and
starts a new game after a game over. In the browser, click the game first.

## Credit

SynthCat Brick Breaker was written by RedCurse, per the README of
[skycoin/cx-games](https://github.com/skycoin/cx-games/tree/main/brick-breaker).
The original README has RedCurse's Skycoin address for those who want to
thank him. The pictures (SynthCat, the four yarn ball frames, the brick and
the background) are the originals. Their origin is not stated, and the
license of this repository is to be decided.

## What changed from the original

The original was in an early stage: SynthCat sat at the top, the ball
bounced off the walls only, and there were eight bricks in a row.

- current CX: `sys/` imports, the glfw handle API, `global` statements and a
  fixed timestep from `glfw.GetTime`
- SynthCat is at the bottom and the ball bounces off the top of the picture,
  further from the middle is more sideways
- four rows of eight bricks, with the ball bouncing off the side it hits
- lives, score, levels that get faster, and a game over
- the yarn ball turns, with its four frames shown five times a second
- the `phx`, `graphical3d`, loop limiter and loop tracker packages are gone
- the score and the messages are drawn with `bitmapfont`

## Run

From this folder, with a cx built with the `cxfx` tag:

`cx --enable=graphics main.cx game.cx draw.cx bitmapfont/bitmapfont.cx bitmapfont/glyphs.cx`

or in the playground under Games.
