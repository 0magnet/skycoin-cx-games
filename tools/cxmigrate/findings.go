package main

import (
	"fmt"
	"sort"
	"strings"
)

// findings lists what the tool cannot fix and a person has to look at.
func findings(p *project, f *parsedFile) []finding {
	var out []finding
	add := func(tok int, format string, args ...any) {
		out = append(out, finding{f.path, f.toks[tok].line, fmt.Sprintf(format, args...)})
	}
	toks := f.toks
	for _, r := range f.regions {
		if _, builtin := importRenames[r.pkg]; builtin {
			add(r.firstTok, "package %q has the name of the built-in package sys/%s, rename the package", r.pkg, r.pkg)
		}
	}
	structs := map[string]bool{}
	for _, pk := range p.pkgs {
		for t := range pk.types {
			structs[t] = true
		}
	}
	var structReturns []string
	for _, fi := range f.funcs {
		pk := p.pkg(fi.pkg)
		names := map[string]string{}
		for n := range pk.globals {
			names[n] = "global"
		}
		for n := range pk.funcs {
			names[n] = "function"
		}
		for n := range pk.types {
			names[n] = "type"
		}
		for n := range pk.imports {
			names[n] = "package"
		}
		sc := f.bodyScope(fi)
		var shadowed []string
		for n := range sc {
			if kind, ok := names[n]; ok {
				shadowed = append(shadowed, fmt.Sprintf("%s (%s)", n, kind))
			}
		}
		sort.Strings(shadowed)
		if len(shadowed) > 0 {
			add(fi.nameTok, "function %s declares locals that shadow a name, rename them: %s", fi.name, strings.Join(shadowed, ", "))
		}
		for _, t := range fi.resultTypes {
			base := strings.TrimLeft(t, "[]0123456789")
			if i := strings.LastIndex(base, "."); i >= 0 {
				base = base[i+1:]
			}
			if structs[base] {
				structReturns = append(structReturns, fi.name)
			}
		}
		for k := fi.lbrace + 1; k < fi.rbrace; k++ {
			if toks[k].kind != tokenIdent || k > 0 && toks[k-1].text == "." || k+3 >= len(toks) || toks[k+1].text != "." {
				continue
			}
			pkg, fn := toks[k].text, toks[k+2].text
			switch {
			case pkg == "glfw" && toks[k+3].text == "(":
				end := f.match[k+3]
				stringArg := false
				for j := k + 4; j < end; j++ {
					if toks[j].kind == tokenString && fn != "CreateWindow" && fn != "SetWindowTitle" {
						stringArg = true
					}
				}
				if stringArg {
					add(k, "glfw.%s takes a quoted window or callback name, the current API uses an i32 window and an unquoted function name", fn)
				}
				if fn == "CreateWindow" && len(splitTop(f, k+4, end)) == 4 {
					add(k, "glfw.CreateWindow has four arguments, the current one is CreateWindow(width, height, title) and returns an i32 window")
				}
			case pkg == "gl" && (fn == "Strs" || fn == "Free" || fn == "Destroy"):
				add(k, "gl.%s is deprecated, gl.ShaderSource takes the source string directly", fn)
			case pkg == "gltext":
				add(k, "gltext.%s does not work in the browser build, use the bitmap font helper", fn)
			case pkg == "os" && fn == "Getwd", pkg == "os" && fn == "GetWorkingDirectory":
				add(k, "os.%s, use a relative asset path so the game runs in the browser", fn)
			case pkg == "str" && (fn == "lt" || fn == "lteq" || fn == "gt" || fn == "gteq"):
				add(k, "str.%s has no direct replacement, use string.OrderingByByteValue", fn)
			}
		}
	}
	if len(structReturns) > 0 {
		add(f.funcs[0].nameTok, "%d functions return a struct (%s), if the compiler rejects them, return the fields or pass the struct in", len(structReturns), strings.Join(structReturns, ", "))
	}
	for _, fi := range f.funcs {
		for k := fi.lbrace + 1; k < fi.rbrace; k++ {
			if toks[k].text == "goto" && k+1 < fi.rbrace {
				label := toks[k+1].text
				found := false
				for j := fi.lbrace + 1; j+1 < fi.rbrace; j++ {
					if toks[j].text == label && toks[j+1].text == ":" && toks[j-1].text != "goto" {
						found = true
					}
				}
				if !found {
					add(k, "goto %s jumps to a label of another function, restructure with a loop or a state variable", label)
				}
			}
		}
	}
	return out
}
