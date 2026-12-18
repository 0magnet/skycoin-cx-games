# bitmapfont

A 5 by 7 pixel font for CX programs that draw with `sys/gl`. `sys/gltext`
does not work in the browser build, this does. It needs no texture and no
file, the glyphs are a table in `glyphs.cx` that `tools/fontgen` writes from
`tools/fontgen/glyphs.txt`.

```
import "bitmapfont"

bitmapfont.TextDraw("SCORE: 120", -0.9, 0.9, 0.0125, -0.02, 1.0, 1.0, 1.0)
var width f32 = bitmapfont.TextWidth("SCORE: 120", 0.0125)
```

`TextDraw(text, x, y, pixelWidth, pixelHeight, red, green, blue)` draws a
text with its top left corner at x and y. A font pixel is pixelWidth by
pixelHeight in the units of the current projection, and a negative
pixelHeight is for a projection where y goes up, such as the default one.
TextDraw binds texture 0 first, and leaves the model view matrix as it is.
A glyph is 5 pixels wide with 1 pixel between glyphs. Capitals, digits and
`! " # % ' ( ) * + , - . / : ; < = > ? [ ] _ |` are drawn, a lowercase
letter draws as its capital, and any other character as a blank.

The playground loads the folder of one game, so a game that uses the library
holds a copy in its own `bitmapfont` folder. `scripts/libs-sync.sh` writes
the copies and a test checks them. `games/font-demo` shows the font.
