// Package games compiles and runs the games with a cx binary.
//
// Set CX to the path of a cx binary built with the cxfx tag, for example
// CX=/path/to/cx go test ./... Without CX the tests are skipped.
package games

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type game struct {
	enable string
	// stdin and want run the game and check its output, empty for a graphical game.
	stdin string
	want  string
}

var gameList = map[string]game{
	"contest-elim": {
		enable: "file,clock,random",
		stdin:  "1\n2\n3\ndone\n\n\n\n\n\n\n\n\n\n\n", want: "WINNER chose #",
	},
	"gem-vault":     {enable: "file,clock,random,graphics"},
	"font-demo":     {enable: "file,clock,random,graphics"},
	"snake":         {enable: "file,clock,random,graphics"},
	"flappy-cat":    {enable: "file,clock,random,graphics"},
	"dropstack":     {enable: "file,clock,random,graphics"},
	"brick-breaker": {enable: "file,clock,random,graphics"},
}

func cxBinary(t *testing.T) string {
	cx := os.Getenv("CX")
	if cx == "" {
		t.Skip("CX is not set")
	}
	return cx
}

// sources lists the .cx files of a game, main.cx first.
func sources(t *testing.T, name string) []string {
	var files []string
	root := filepath.Join("games", name)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".cx") {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(files, func(i, j int) bool {
		main := filepath.Join(root, "main.cx")
		if (files[i] == main) != (files[j] == main) {
			return files[i] == main
		}
		return files[i] < files[j]
	})
	return files
}

func TestEveryGameIsListed(t *testing.T) {
	entries, err := os.ReadDir("games")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if _, ok := gameList[e.Name()]; !ok && e.IsDir() {
			t.Errorf("games/%s is not in gameList", e.Name())
		}
	}
}

// A copy of a library in a game must equal the source of record in libs.
func TestLibraryCopiesAreCurrent(t *testing.T) {
	libs, _ := filepath.Glob("libs/*")
	for _, lib := range libs {
		copies, _ := filepath.Glob(filepath.Join("games", "*", filepath.Base(lib)))
		for _, dir := range copies {
			files, _ := filepath.Glob(filepath.Join(lib, "*.cx"))
			for _, f := range files {
				want, _ := os.ReadFile(f)
				got, err := os.ReadFile(filepath.Join(dir, filepath.Base(f)))
				if err != nil || string(got) != string(want) {
					t.Errorf("%s differs from %s, run scripts/libs-sync.sh", dir, f)
				}
			}
		}
	}
}

func TestGamesCompile(t *testing.T) {
	cx := cxBinary(t)
	for name, g := range gameList {
		t.Run(name, func(t *testing.T) {
			args := append([]string{"--ast", "--enable=" + g.enable}, sources(t, name)...)
			out, err := exec.Command(cx, args...).CombinedOutput()
			if err != nil || strings.Contains(string(out), "error:") {
				t.Fatalf("cx --ast failed: %v\n%s", err, out)
			}
		})
	}
}

func TestGamesRun(t *testing.T) {
	cx := cxBinary(t)
	for name, g := range gameList {
		if g.want == "" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			args := append([]string{"--enable=" + g.enable}, sources(t, name)...)
			cmd := exec.Command(cx, args...)
			cmd.Stdin = strings.NewReader(g.stdin)
			out, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(out), g.want) {
				t.Fatalf("run failed: %v\n%s", err, out)
			}
		})
	}
}
