package main

import (
	"fmt"
	"os"
	"testing"
)

func TestMazes(t *testing.T) {
	for _, seed := range seeds {
		m := generate(seed)
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			for y := 0; y < lines; y++ {
				for x := 0; x < columns; x++ {
					border := y == 0 || y == lines-1 || x == 0 || x == columns-1
					if border && m[y][x] != '#' {
						t.Errorf("border open at line %d column %d", y, x)
					}
					if !openCell(&m, y, x) {
						continue
					}
					n := 0
					for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						if openCell(&m, y+d[0], x+d[1]) {
							n++
						}
					}
					if n < 2 {
						t.Errorf("dead end at line %d column %d", y, x)
					}
				}
			}
			seen := map[[2]int]bool{{23, 13}: true}
			queue := [][2]int{{23, 13}}
			for len(queue) > 0 {
				p := queue[0]
				queue = queue[1:]
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					q := [2]int{p[0] + d[0], p[1] + d[1]}
					if openCell(&m, q[0], q[1]) && !seen[q] {
						seen[q] = true
						queue = append(queue, q)
					}
				}
			}
			gems := 0
			for y := 0; y < lines; y++ {
				for x := 0; x < columns; x++ {
					if m[y][x] == '.' || m[y][x] == 'o' {
						gems++
						if !seen[[2]int{y, x}] {
							t.Errorf("gem at line %d column %d is unreachable", y, x)
						}
					}
				}
			}
			if gems > 900 {
				t.Errorf("%d gems, the game holds 1000", gems)
			}
			for _, p := range [][2]int{{23, 13}, {23, 14}, {11, 13}, {14, 11}, {14, 13}, {14, 15}, {13, 14}} {
				if !openCell(&m, p[0], p[1]) {
					t.Errorf("cell %v must be open", p)
				}
			}
			if m[12][13] != '-' || m[12][14] != '-' {
				t.Errorf("no gate")
			}
		})
	}
}

func TestCommittedMazesAreCurrent(t *testing.T) {
	b, err := os.ReadFile("../../games/gem-vault/mazes.cx")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != source() {
		t.Error("games/gem-vault/mazes.cx is not the output of tools/mazegen, run go run ./tools/mazegen > games/gem-vault/mazes.cx")
	}
}
