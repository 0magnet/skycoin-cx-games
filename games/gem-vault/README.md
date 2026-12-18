# Gem Vault

A maze chase game. You fly a scout through a vault, take every gem and keep
away from four patrol drones. The coils in the corners stun the drones for a
few seconds, and a stunned drone you touch is sent back to its garage in the
middle. Take all the gems to go to the next maze. There are three mazes and
three lives.

Keys: the arrow keys or W, A, S and D. In the browser, click the game first.

The drones, each with its own look:

| Drone | Look |
| ----- | ---- |
| Rivet | a rust coloured square with bolts and two feet |
| Cog | a steel gear that turns |
| Sprocket | a green wedge |
| Flange | a magenta hexagon with a blinking aerial |

## Credit

The engine is the Pacman game by [galah4d](https://github.com/galah4d) from
[skycoin/cx-games](https://github.com/skycoin/cx-games/tree/main/pacman):
the grid movement, the collision, the chase and scatter AI of the drones,
the release of drones from the garage, the timers and the OpenGL drawing
code. The name, the look, the drones and the mazes are new.

## What changed from the original

- the player is a flapping dart, the enemies are four drones with their own
  shapes, the pickups are gems and coils, and the colours are new
- three new mazes, made by `tools/mazegen` (`mazes.cx`), mirrored left to
  right, with no dead ends, and the level picks the maze
- the power pellet is now a coil that stuns the drones
- the old glfw handle API, `sys/` imports, `global` statements and string
  functions of current CX, done with `tools/cxmigrate`
- the drones and the held-key moves step at a fixed timestep from
  `glfw.GetTime`, and a slow frame is made up by the next ones
- a level restart no longer jumps between functions with `goto`, and it
  clears the gem list, which the original let grow on every level
- the window is smaller, so the whole maze fits in the browser

The score is printed when the game ends. The original had no text drawing,
and neither has this port yet.

## Run

`cx --enable=graphics main.cx board.cx drones.cx entities.cx input.cx mazes.cx render.cx timing.cx graphical2d/*.cx scout/scout.cx`
with a cx built with the `cxfx` tag, or in the playground under Games. The
test `games_test.go` compiles it, and the playground's `games-gem-vault`
browser test loads it, draws it and sends it keys.
