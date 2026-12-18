package main

import (
	"os"
	"testing"
)

func TestGlyphsAreComplete(t *testing.T) {
	text, err := os.ReadFile("glyphs.txt")
	if err != nil {
		t.Fatal(err)
	}
	glyphs, err := glyphsParse(string(text))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ:.,!?-+/()%=<>'\"_ " {
		if c == ' ' {
			continue
		}
		if glyphs[byte(c)] == nil {
			t.Errorf("no glyph for %q", c)
		}
	}
}

func TestCommittedGlyphTableIsCurrent(t *testing.T) {
	text, _ := os.ReadFile("glyphs.txt")
	glyphs, err := glyphsParse(string(text))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../../libs/bitmapfont/glyphs.cx")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != source(glyphs) {
		t.Error("libs/bitmapfont/glyphs.cx is stale, run go run ./tools/fontgen > libs/bitmapfont/glyphs.cx")
	}
}
