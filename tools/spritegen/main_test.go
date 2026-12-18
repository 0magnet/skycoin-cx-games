package main

import (
	"image/png"
	"os"
	"testing"
)

func TestCommittedSheetIsCurrent(t *testing.T) {
	f, err := os.Open("../../games/flappy-cat/assets/textures/cat.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	want := sheetDraw()
	if got.Bounds() != want.Bounds() {
		t.Fatalf("size %v, want %v", got.Bounds(), want.Bounds())
	}
	for y := 0; y < want.Bounds().Dy(); y++ {
		for x := 0; x < want.Bounds().Dx(); x++ {
			gr, gg, gb, ga := got.At(x, y).RGBA()
			wr, wg, wb, wa := want.At(x, y).RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("pixel %d,%d differs, run go run ./tools/spritegen games/flappy-cat/assets/textures/cat.png", x, y)
			}
		}
	}
}
