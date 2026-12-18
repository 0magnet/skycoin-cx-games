package main

import (
	"strings"
	"testing"
)

const oldMain = `package main

import "gl"
import "glfw"
import "app"

var score i32
var name str

func main () {
	glfw.Init()
	score = 1
	str.print("hi")
	if name == "x" || name != "y" {
		app.Count = app.Count + 1
	}
	var line str = name + "!"
	str.print(line)
}

func other () (out i32) { global score
	out = score
}
`

const oldApp = `package app

var Count i32

func Step () {
	Count = 2
}
`

func TestMigrateRewritesOldSource(t *testing.T) {
	out, found := migrate(map[string][]byte{"main.cx": []byte(oldMain), "app.cx": []byte(oldApp)})
	got := string(out["main.cx"])
	for _, want := range []string{
		`import "sys/gl"`,
		`import "sys/glfw"`,
		`import "sys/string"`,
		"\tglobal app.Count, name, score\n",
		`string.PrintLine("hi")`,
		`string.EqualityByByteValue(name, "x") || !string.EqualityByByteValue(name, "y")`,
		`string.Concatenation(name, "!")`,
		"func other () (out i32) {\n\tglobal score\n\tout = score",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "str.print") {
		t.Errorf("str.print left in\n%s", got)
	}
	if !strings.Contains(string(out["app.cx"]), "func Step () {\n\tglobal Count\n") {
		t.Errorf("app.cx lacks its global statement:\n%s", out["app.cx"])
	}
	if len(found) != 0 {
		t.Errorf("unexpected findings %v", found)
	}
}

func TestMigrateIsStable(t *testing.T) {
	once, _ := migrate(map[string][]byte{"main.cx": []byte(oldMain), "app.cx": []byte(oldApp)})
	twice, _ := migrate(once)
	for k := range once {
		if string(once[k]) != string(twice[k]) {
			t.Errorf("second run changed %s:\n%s", k, twice[k])
		}
	}
}

func TestMigrateFlagsWhatItCannotFix(t *testing.T) {
	src := `package main

import "glfw"

var size i32

func run (size i32) {
	glfw.MakeContextCurrent("window")
	goto missing
}
`
	_, found := migrate(map[string][]byte{"a.cx": []byte(src)})
	var all []string
	for _, f := range found {
		all = append(all, f.msg)
	}
	text := strings.Join(all, "\n")
	for _, want := range []string{"shadow", "quoted window", "label of another function"} {
		if !strings.Contains(text, want) {
			t.Errorf("no finding about %q in\n%s", want, text)
		}
	}
}
