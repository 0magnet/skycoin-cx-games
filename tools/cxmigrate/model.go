package main

import (
	"sort"
	"strings"
)

type importInfo struct {
	tok   int
	path  string
	alias string
}

type funcInfo struct {
	name        string
	pkg         string
	nameTok     int
	lbrace      int
	rbrace      int
	resultTypes []string
	params      map[string]string
	results     map[string]string
}

type regionInfo struct {
	pkg         string
	imports     []importInfo
	insertAt    int
	firstTok    int
	lastImport  int
	hasImportAt bool
}

type pkgInfo struct {
	globals map[string]string
	funcs   map[string]*funcInfo
	types   map[string]bool
	imports map[string]string
}

type parsedFile struct {
	path    string
	src     []byte
	toks    []token
	match   []int
	funcs   []*funcInfo
	regions []*regionInfo
}

type project struct {
	pkgs  map[string]*pkgInfo
	files []*parsedFile
}

func (p *project) pkg(name string) *pkgInfo {
	if p.pkgs[name] == nil {
		p.pkgs[name] = &pkgInfo{globals: map[string]string{}, funcs: map[string]*funcInfo{}, types: map[string]bool{}, imports: map[string]string{}}
	}
	return p.pkgs[name]
}

func lineTypeText(f *parsedFile, from int) string {
	var parts []string
	line := f.toks[from-1].line
	for j := from; j < len(f.toks) && f.toks[j].line == line && f.toks[j].text != "="; j++ {
		parts = append(parts, f.toks[j].text)
	}
	return strings.Join(parts, "")
}

// parseFile finds the packages, imports, globals, types and functions of one file.
func parseFile(p *project, path string, src []byte) *parsedFile {
	f := &parsedFile{path: path, src: src, toks: tokenize(src)}
	f.match = bracketMatch(f.toks)
	toks := f.toks
	var region *regionInfo
	pkgName := ""
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.kind == tokenPunct && (t.text == "(" || t.text == "{" || t.text == "[") && f.match[i] > i {
			i = f.match[i]
			continue
		}
		if t.kind != tokenIdent {
			continue
		}
		switch t.text {
		case "package":
			if i+1 < len(toks) {
				pkgName = toks[i+1].text
				region = &regionInfo{pkg: pkgName, insertAt: toks[i+1].end, firstTok: i, lastImport: -1}
				f.regions = append(f.regions, region)
				p.pkg(pkgName)
				i++
			}
		case "import":
			if region == nil {
				continue
			}
			j := i + 1
			alias := ""
			if j < len(toks) && toks[j].kind != tokenString && toks[j].text != "(" {
				alias = toks[j].text
				j++
			}
			if j < len(toks) && toks[j].kind == tokenString {
				region.imports = append(region.imports, importInfo{tok: j, path: stringLiteralValue(toks[j]), alias: alias})
				p.pkg(pkgName).imports[importName(alias, stringLiteralValue(toks[j]))] = stringLiteralValue(toks[j])
				region.insertAt = toks[j].end
				i = j
			}
		case "var", "const":
			if region == nil {
				continue
			}
			j := i + 1
			if j < len(toks) && toks[j].text == "(" {
				end := f.match[j]
				prevLine := -1
				for k := j + 1; k < end; k++ {
					if toks[k].line != prevLine && toks[k].kind == tokenIdent {
						k = f.collectGlobals(p, pkgName, k)
					}
					prevLine = toks[k].line
					if toks[k].text == "(" || toks[k].text == "{" {
						if f.match[k] > k {
							k = f.match[k]
						}
					}
				}
				i = end
			} else {
				f.collectGlobals(p, pkgName, j)
			}
		case "type":
			if region != nil && i+1 < len(toks) && toks[i+1].kind == tokenIdent {
				p.pkg(pkgName).types[toks[i+1].text] = true
			}
		case "func":
			if region == nil {
				continue
			}
			fi := f.parseFunc(i, pkgName)
			if fi != nil {
				f.funcs = append(f.funcs, fi)
				p.pkg(pkgName).funcs[fi.name] = fi
				i = fi.rbrace
			}
		}
	}
	return f
}

func (f *parsedFile) collectGlobals(p *project, pkg string, j int) int {
	toks := f.toks
	var names []string
	k := j
	for k < len(toks) && toks[k].kind == tokenIdent {
		names = append(names, toks[k].text)
		k++
		if k < len(toks) && toks[k].text == "," {
			k++
			continue
		}
		break
	}
	typ := ""
	if k < len(toks) && toks[k].line == toks[k-1].line {
		typ = lineTypeText(f, k+1)
		if toks[k].text == "=" {
			typ = ""
		} else {
			typ = toks[k].text + typ
		}
	}
	for _, n := range names {
		p.pkg(pkg).globals[n] = typ
	}
	return k - 1
}

func splitTop(f *parsedFile, from, to int) [][]token {
	var out [][]token
	var cur []token
	for k := from; k < to; k++ {
		t := f.toks[k]
		if t.text == "(" || t.text == "[" || t.text == "{" {
			end := f.match[k]
			if end > k && end < to {
				cur = append(cur, f.toks[k:end+1]...)
				k = end
				continue
			}
		}
		if t.text == "," {
			out = append(out, cur)
			cur = nil
			continue
		}
		cur = append(cur, t)
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

func joinTokens(ts []token) string {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(t.text)
	}
	return b.String()
}

func (f *parsedFile) paramNames(from, to int) (map[string]string, []string) {
	names := map[string]string{}
	var types []string
	entries := splitTop(f, from, to)
	named := false
	for _, e := range entries {
		if len(e) >= 2 && e[0].kind == tokenIdent && e[1].text != "." {
			named = true
		}
	}
	pending := []string{}
	for _, e := range entries {
		switch {
		case len(e) >= 2 && e[0].kind == tokenIdent && e[1].text != ".":
			typ := joinTokens(e[1:])
			for _, n := range pending {
				names[n] = typ
				types = append(types, typ)
			}
			pending = nil
			names[e[0].text] = typ
			types = append(types, typ)
		case len(e) == 1 && e[0].kind == tokenIdent && named:
			pending = append(pending, e[0].text)
		default:
			types = append(types, joinTokens(e))
		}
	}
	return names, types
}

func (f *parsedFile) parseFunc(i int, pkg string) *funcInfo {
	toks := f.toks
	j := i + 1
	if j >= len(toks) {
		return nil
	}
	if toks[j].text == "(" {
		return nil
	}
	if toks[j].kind != tokenIdent {
		return nil
	}
	fi := &funcInfo{name: toks[j].text, pkg: pkg, nameTok: j}
	j++
	if j >= len(toks) || toks[j].text != "(" || f.match[j] < 0 {
		return nil
	}
	fi.params, _ = f.paramNames(j+1, f.match[j])
	j = f.match[j] + 1
	fi.results = map[string]string{}
	if j < len(toks) && toks[j].text == "(" && f.match[j] > 0 {
		var types []string
		fi.results, types = f.paramNames(j+1, f.match[j])
		fi.resultTypes = types
		j = f.match[j] + 1
	}
	for j < len(toks) && toks[j].text != "{" {
		j++
	}
	if j >= len(toks) || f.match[j] < 0 {
		return nil
	}
	fi.lbrace = j
	fi.rbrace = f.match[j]
	return fi
}

// scope maps a name visible in a function to its declared type text.
type scope struct {
	types map[string]string
}

func (f *parsedFile) bodyScope(fi *funcInfo) map[string]string {
	sc := map[string]string{}
	for n, t := range fi.params {
		sc[n] = t
	}
	for n, t := range fi.results {
		sc[n] = t
	}
	toks := f.toks
	for k := fi.lbrace + 1; k < fi.rbrace; k++ {
		switch toks[k].text {
		case "var":
			m := k + 1
			var names []string
			for m < fi.rbrace && toks[m].kind == tokenIdent {
				names = append(names, toks[m].text)
				m++
				if toks[m].text == "," {
					m++
					continue
				}
				break
			}
			typ := ""
			if m < fi.rbrace && toks[m].line == toks[m-1].line && toks[m].text != "=" {
				typ = toks[m].text + lineTypeText(f, m+1)
			}
			for _, n := range names {
				sc[n] = typ
			}
		case ":=":
			m := k - 1
			var names []string
			for m > fi.lbrace && toks[m].kind == tokenIdent {
				names = append(names, toks[m].text)
				if toks[m-1].text == "," {
					m -= 2
					continue
				}
				break
			}
			typ := ""
			if len(names) == 1 && k+1 < fi.rbrace && toks[k+1].kind == tokenString {
				typ = "str"
			}
			for _, n := range names {
				sc[n] = typ
			}
		}
	}
	return sc
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func importName(alias, importPath string) string {
	if alias != "" {
		return alias
	}
	return importPath[strings.LastIndex(importPath, "/")+1:]
}
