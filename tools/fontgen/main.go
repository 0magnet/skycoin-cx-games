// Command fontgen writes the glyph table of the bitmapfont library as CX
// source from tools/fontgen/glyphs.txt.
//
//	go run ./tools/fontgen > libs/bitmapfont/glyphs.cx
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	firstCode = 32
	lastCode  = 126
	glyphRows = 7
)

// glyphsParse reads the blocks of glyphs.txt into the rows of each character.
func glyphsParse(text string) (map[byte][]int, error) {
	glyphs := map[byte][]int{}
	var current byte
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "//"):
		case strings.HasPrefix(line, "="):
			if len(line) != 2 {
				return nil, fmt.Errorf("bad glyph header %q", line)
			}
			current = line[1]
			glyphs[current] = nil
		case line == "":
		default:
			if len(line) != 5 {
				return nil, fmt.Errorf("glyph %q row %q is not 5 columns", current, line)
			}
			row := 0
			for _, c := range line {
				row <<= 1
				switch c {
				case '#':
					row |= 1
				case '.':
				default:
					return nil, fmt.Errorf("glyph %q row %q has %q", current, line, c)
				}
			}
			glyphs[current] = append(glyphs[current], row)
		}
	}
	for c, rows := range glyphs {
		if len(rows) != glyphRows {
			return nil, fmt.Errorf("glyph %q has %d rows", c, len(rows))
		}
	}
	return glyphs, sc.Err()
}

func source(glyphs map[byte][]int) string {
	var b strings.Builder
	b.WriteString("package bitmapfont\n\n// Written by tools/fontgen from glyphs.txt, do not edit. Each glyph is 7 rows,\n// the lowest 5 bits of a row are its pixels, the highest bit is the leftmost.\n\nvar GLYPH_ROWS []i32 = []i32{\n")
	for code := firstCode; code <= lastCode; code++ {
		rows := glyphs[byte(code)]
		if rows == nil {
			rows = make([]int, glyphRows)
		}
		fmt.Fprintf(&b, "  ")
		for i, r := range rows {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%d", r)
		}
		fmt.Fprintf(&b, ", // %q\n", rune(code))
	}
	b.WriteString("}\n")
	return b.String()
}

func main() {
	text, err := os.ReadFile("tools/fontgen/glyphs.txt")
	if err == nil {
		var glyphs map[byte][]int
		if glyphs, err = glyphsParse(string(text)); err == nil {
			_, err = os.Stdout.WriteString(source(glyphs))
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fontgen:", err)
		os.Exit(1)
	}
}
