# Snake

The classic. Steer the snake to the food, every food is 5 points and makes
the snake longer, and do not hit a wall or yourself. ENTER starts a new game
after a game over.

Keys: the arrow keys or W, A, S and D. In the browser, click the game first.

## Credit

Snake v1.0 was written by Lunier, per the README of
[skycoin/cx-games](https://github.com/skycoin/cx-games/tree/main/snake)
(its git history is by corpusc, Zerin Tursic and galah4d). The original
README has Lunier's Skycoin address for those who want to thank him. The
four textures, the snake head and body, the food (a cloud) and the
background tile, are the originals. Their origin is not stated, and the
license of this repository is to be decided.

## What changed from the original

- current CX: `sys/` imports, the glfw handle API, `global` statements and
  string functions, with `tools/cxmigrate` for the first pass
- the score and the game over text are drawn with `bitmapfont`, since
  `sys/gltext` does not work in the browser, and the TTF font is not used
- textures load by a relative path (`assets/textures/...`) and not from the
  working directory plus `../`, so it runs in the browser and from the game
  folder
- the snake moves at a fixed timestep from `glfw.GetTime`
- a turn is kept until the next move, and checked against the last move, so
  two quick key presses cannot turn the snake into itself
- the snake can be as long as the field (the original stopped at 99 cells)
  and the food can be on the last row and column
- restart no longer uses `goto`
- the cell, position and player types of `internal/stuff` are plain global
  arrays, and the unused textures and the font are left out

## Run

From this folder, with a cx built with the `cxfx` tag:

`cx --enable=graphics main.cx snake.cx draw.cx bitmapfont/bitmapfont.cx bitmapfont/glyphs.cx`

or in the playground under Games.
