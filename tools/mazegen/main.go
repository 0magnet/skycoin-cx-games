// Command mazegen writes the mazes of Gem Vault as CX source. A maze is 28
// columns by 31 lines, mirrored left to right, with thick walls, no dead
// ends and a drone garage in the middle at the place the game expects it.
//
//	go run ./tools/mazegen > games/gem-vault/mazes.cx
package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
)

const (
	columns = 28
	lines   = 31
)

var seeds = []int64{7, 21, 1337}

type maze [lines][columns]byte

var nodeLines = []int{1, 4, 7, 11, 14, 17, 20, 23, 26, 29}
var nodeColumns = []int{1, 4, 7, 10, 13}

func inGarage(line, column int) bool { return line >= 12 && line <= 16 && column >= 10 && column <= 13 }

type edge struct{ a, b [2]int }

func generate(seed int64) maze {
	rng := rand.New(rand.NewSource(seed))
	var half [lines][14]byte
	for y := range half {
		for x := range half[y] {
			half[y][x] = '#'
		}
	}
	node := func(line, column int) bool {
		for _, l := range nodeLines {
			for _, c := range nodeColumns {
				if l == line && c == column {
					return !inGarage(line, column)
				}
			}
		}
		return false
	}
	var edges []edge
	for _, l := range nodeLines {
		for i, c := range nodeColumns {
			if !node(l, c) {
				continue
			}
			if i+1 < len(nodeColumns) && node(l, nodeColumns[i+1]) {
				edges = append(edges, edge{[2]int{l, c}, [2]int{l, nodeColumns[i+1]}})
			}
		}
	}
	for i, l := range nodeLines {
		for _, c := range nodeColumns {
			if i+1 < len(nodeLines) && node(l, c) && node(nodeLines[i+1], c) {
				edges = append(edges, edge{[2]int{l, c}, [2]int{nodeLines[i+1], c}})
			}
		}
	}
	rng.Shuffle(len(edges), func(i, j int) { edges[i], edges[j] = edges[j], edges[i] })
	parent := map[[2]int][2]int{}
	var find func(p [2]int) [2]int
	find = func(p [2]int) [2]int {
		if q, ok := parent[p]; ok && q != p {
			parent[p] = find(q)
			return parent[p]
		}
		parent[p] = p
		return p
	}
	degree := map[[2]int]int{}
	carve := func(e edge) {
		for y := min(e.a[0], e.b[0]); y <= max(e.a[0], e.b[0]); y++ {
			for x := min(e.a[1], e.b[1]); x <= max(e.a[1], e.b[1]); x++ {
				half[y][x] = '.'
			}
		}
		degree[e.a]++
		degree[e.b]++
	}
	used := map[int]bool{}
	for i, e := range edges {
		ra, rb := find(e.a), find(e.b)
		if ra != rb {
			parent[ra] = rb
			carve(e)
			used[i] = true
		}
	}
	for i, e := range edges {
		if !used[i] && rng.Intn(100) < 30 {
			carve(e)
			used[i] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for _, l := range nodeLines {
			for _, c := range nodeColumns {
				p := [2]int{l, c}
				if !node(l, c) {
					continue
				}
				d := degree[p]
				if c == 13 {
					d++
				}
				if d >= 2 {
					continue
				}
				for i, e := range edges {
					if !used[i] && (e.a == p || e.b == p) {
						carve(e)
						used[i] = true
						changed = true
						break
					}
				}
			}
		}
	}
	// the garage, its walls and the gate, and the corridors above and below
	for y := 11; y <= 17; y++ {
		for x := 10; x <= 13; x++ {
			switch {
			case y == 12 && x == 13:
				half[y][x] = '-'
			case y == 12 || y == 16 || x == 10:
				half[y][x] = '#'
			case y == 11 || y == 17:
				half[y][x] = ' '
			default:
				half[y][x] = ' '
			}
		}
	}
	for x := 10; x <= 13; x++ {
		half[11][x], half[17][x] = '.', '.'
	}
	for x := 0; x < 14; x++ {
		half[0][x], half[30][x] = '#', '#'
	}
	var m maze
	for y := range half {
		for x := 0; x < 14; x++ {
			m[y][x] = half[y][x]
			m[y][27-x] = half[y][x]
		}
		m[y][0], m[y][27] = '#', '#'
	}
	for _, p := range [][2]int{{1, 1}, {1, 26}, {29, 1}, {29, 26}} {
		m[p[0]][p[1]] = 'o'
	}
	for _, p := range [][2]int{{23, 13}, {23, 14}, {11, 13}, {11, 14}} {
		m[p[0]][p[1]] = ' '
	}
	return m
}

func openCell(m *maze, y, x int) bool {
	return y >= 0 && y < lines && x >= 0 && x < columns && m[y][x] != '#' && m[y][x] != '-'
}

func (m *maze) text() string {
	var b strings.Builder
	for _, r := range m {
		b.Write(r[:])
		b.WriteString("\n")
	}
	return b.String()
}

func source() string {
	var b strings.Builder
	b.WriteString("package main\n\n// Written by tools/mazegen, do not edit. # wall, . gem, o coil, - gate,\n// space an empty path. Maze number m has its lines at 31*m in MAZE_LINES.\n\nvar MAZE_COUNT i32 = " + fmt.Sprint(len(seeds)) + "\n\nvar MAZE_LINES []str = []str{\n")
	for _, s := range seeds {
		m := generate(s)
		for _, r := range m {
			fmt.Fprintf(&b, "  %q,\n", string(r[:]))
		}
	}
	b.WriteString("}\n")
	return b.String()
}

func main() {
	if _, err := os.Stdout.WriteString(source()); err != nil {
		os.Exit(1)
	}
}
