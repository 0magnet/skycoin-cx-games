// Package games compiles and runs the games with a cx binary.
//
// Set CX to the path of a cx binary built with the cxfx tag, for example
// CX=/path/to/cx go test ./... Without CX the tests are skipped.
package games

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type game struct {
	name   string
	files  []string
	enable string
	// stdin and want run the game and check its output, empty for a graphical game.
	stdin string
	want  string
}

var gameList = []game{
	{
		name: "contest-elim", files: []string{"main.cx"}, enable: "file,clock,random",
		stdin: "1\n2\n3\ndone\n\n\n\n\n\n\n\n\n\n\n", want: "WINNER chose #",
	},
}

func cxBinary(t *testing.T) string {
	cx := os.Getenv("CX")
	if cx == "" {
		t.Skip("CX is not set")
	}
	return cx
}

func TestGamesCompile(t *testing.T) {
	cx := cxBinary(t)
	for _, g := range gameList {
		t.Run(g.name, func(t *testing.T) {
			args := []string{"--ast", "--enable=" + g.enable}
			for _, f := range g.files {
				args = append(args, filepath.Join("games", g.name, f))
			}
			out, err := exec.Command(cx, args...).CombinedOutput()
			if err != nil || strings.Contains(string(out), "error:") {
				t.Fatalf("cx --ast failed: %v\n%s", err, out)
			}
		})
	}
}

func TestGamesRun(t *testing.T) {
	cx := cxBinary(t)
	for _, g := range gameList {
		if g.want == "" {
			continue
		}
		t.Run(g.name, func(t *testing.T) {
			args := []string{"--enable=" + g.enable}
			for _, f := range g.files {
				args = append(args, filepath.Join("games", g.name, f))
			}
			cmd := exec.Command(cx, args...)
			cmd.Stdin = strings.NewReader(g.stdin)
			out, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(out), g.want) {
				t.Fatalf("run failed: %v\n%s", err, out)
			}
		})
	}
}
