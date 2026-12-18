// Command spritegen draws the sprite sheet of Flappy Cat, an orange cat
// with white wings, two frames of 32 by 32 pixels side by side. The art is
// drawn from shapes and is original to this repository.
//
//	go run ./tools/spritegen games/flappy-cat/assets/textures/cat.png
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const (
	frameSize  = 32
	frameCount = 2
	samples    = 4
)

type point struct{ x, y float64 }

type shape struct {
	color  color.NRGBA
	inside func(p point) bool
}

func ellipse(cx, cy, rx, ry, angle float64) func(point) bool {
	cos, sin := math.Cos(angle), math.Sin(angle)
	return func(p point) bool {
		dx, dy := p.x-cx, p.y-cy
		u, v := dx*cos+dy*sin, -dx*sin+dy*cos
		return (u*u)/(rx*rx)+(v*v)/(ry*ry) <= 1
	}
}

func triangle(a, b, c point) func(point) bool {
	side := func(p, q, r point) float64 { return (p.x-r.x)*(q.y-r.y) - (q.x-r.x)*(p.y-r.y) }
	return func(p point) bool {
		d1, d2, d3 := side(p, a, b), side(p, b, c), side(p, c, a)
		return !((d1 < 0 || d2 < 0 || d3 < 0) && (d1 > 0 || d2 > 0 || d3 > 0))
	}
}

func segment(a, b point, width float64) func(point) bool {
	return func(p point) bool {
		dx, dy := b.x-a.x, b.y-a.y
		t := ((p.x-a.x)*dx + (p.y-a.y)*dy) / (dx*dx + dy*dy)
		t = math.Max(0, math.Min(1, t))
		return math.Hypot(p.x-(a.x+t*dx), p.y-(a.y+t*dy)) <= width/2
	}
}

var (
	outline = color.NRGBA{60, 36, 30, 255}
	orange  = color.NRGBA{240, 150, 50, 255}
	stripe  = color.NRGBA{200, 100, 30, 255}
	white   = color.NRGBA{255, 255, 255, 255}
	feather = color.NRGBA{200, 225, 255, 255}
	pink    = color.NRGBA{255, 140, 160, 255}
	black   = color.NRGBA{20, 20, 20, 255}
)

// shapesDraw returns the layers of a frame from back to front. A frame has
// its wings up or down.
func shapesDraw(wingsUp bool) []shape {
	wingY, wingTilt := 22.0, 0.5
	if wingsUp {
		wingY, wingTilt = 10.0, -0.5
	}
	var s []shape
	add := func(c color.NRGBA, f func(point) bool) { s = append(s, shape{c, f}) }
	// wings, behind the head
	for _, side := range []float64{-1, 1} {
		cx, tilt := 16+side*12.5, wingTilt*-side
		add(outline, ellipse(cx, wingY, 6.5, 3.8, tilt))
		add(feather, ellipse(cx, wingY, 5.5, 2.9, tilt))
	}
	// ears
	for _, side := range []float64{-1, 1} {
		a, b, c := point{16 + side*10, 12}, point{16 + side*9, 1}, point{16 + side*3, 7}
		add(outline, triangle(point{a.x + side, a.y + 1}, point{b.x + side*0.5, b.y - 1.5}, point{c.x - side, c.y - 1})) // a little larger
		add(orange, triangle(a, b, c))
		add(pink, triangle(point{16 + side*8.5, 10}, point{16 + side*8, 4.5}, point{16 + side*5, 8}))
	}
	// head
	add(outline, ellipse(16, 18, 12.2, 11, 0))
	add(orange, ellipse(16, 18, 11, 9.8, 0))
	// forehead stripes
	for _, x := range []float64{12.5, 16, 19.5} {
		add(stripe, segment(point{x, 9.5}, point{x, 12.5}, 1.4))
	}
	// eyes
	for _, side := range []float64{-1, 1} {
		add(white, ellipse(16+side*4.5, 17, 3, 3.3, 0))
		add(black, ellipse(16+side*4.2, 17.5, 1.6, 2.1, 0))
		add(white, ellipse(16+side*4.7, 16.4, 0.6, 0.6, 0))
	}
	// nose, mouth and whiskers
	add(pink, triangle(point{14.6, 21.2}, point{17.4, 21.2}, point{16, 23}))
	add(outline, segment(point{16, 23}, point{16, 24.5}, 0.8))
	add(outline, segment(point{16, 24.5}, point{14.2, 25.6}, 0.8))
	add(outline, segment(point{16, 24.5}, point{17.8, 25.6}, 0.8))
	for _, side := range []float64{-1, 1} {
		add(outline, segment(point{16 + side*7, 22}, point{16 + side*12, 20.6}, 0.7))
		add(outline, segment(point{16 + side*7, 23.5}, point{16 + side*12, 24.2}, 0.7))
	}
	return s
}

func sheetDraw() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, frameSize*frameCount, frameSize))
	for frame := 0; frame < frameCount; frame++ {
		shapes := shapesDraw(frame == 1)
		for py := 0; py < frameSize; py++ {
			for px := 0; px < frameSize; px++ {
				var r, g, b, a float64
				for sy := 0; sy < samples; sy++ {
					for sx := 0; sx < samples; sx++ {
						p := point{float64(px) + (float64(sx)+0.5)/samples, float64(py) + (float64(sy)+0.5)/samples}
						for i := len(shapes) - 1; i >= 0; i-- {
							if shapes[i].inside(p) {
								c := shapes[i].color
								r, g, b, a = r+float64(c.R), g+float64(c.G), b+float64(c.B), a+255
								break
							}
						}
					}
				}
				n := float64(samples * samples)
				if a > 0 {
					img.SetNRGBA(frame*frameSize+px, py, color.NRGBA{uint8(r/(a/255) + 0.5), uint8(g/(a/255) + 0.5), uint8(b/(a/255) + 0.5), uint8(a/n + 0.5)})
				}
			}
		}
	}
	return img
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: spritegen out.png")
		os.Exit(2)
	}
	f, err := os.Create(os.Args[1])
	if err == nil {
		err = png.Encode(f, sheetDraw())
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "spritegen:", err)
		os.Exit(1)
	}
}
