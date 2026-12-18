package main

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

var importRenames = map[string]string{
	"gl": "sys/gl", "glfw": "sys/glfw", "gltext": "sys/gltext",
	"al": "sys/al", "os": "sys/os", "time": "sys/time",
}

var builtinPackages = map[string]bool{
	"gl": true, "glfw": true, "gltext": true, "al": true, "os": true, "time": true, "string": true,
}

var stringRenames = map[string]string{
	"concat": "Concatenation", "i8": "ParseDecimalI8", "i16": "ParseDecimalI16",
	"i32": "ParseDecimalI32", "i64": "ParseDecimalI64", "ui8": "ParseDecimalUI8",
	"ui16": "ParseDecimalUI16", "ui32": "ParseDecimalUI32", "ui64": "ParseDecimalUI64",
	"f32": "ParseFloatF32", "f64": "ParseFloatF64", "print": "PrintLine",
	"substr": "SubstringByByteRange", "index": "ByteIndexOfFirstSubstring",
	"lastindex": "ByteIndexOfLastSubstring", "trimspace": "TrimSurroundingWhitespace",
	"equal_by_value": "EqualityByByteValue", "equal_by_pointer": "EqualityByHeapPointer",
	"compare_by_value": "OrderingByByteValue", "eq": "EqualityByByteValue",
}

type edit struct {
	start, end int
	text       string
}

type finding struct {
	file string
	line int
	msg  string
}

func (f finding) String() string { return fmt.Sprintf("%s:%d: %s", f.file, f.line, f.msg) }

func applyEdits(src []byte, edits []edit) ([]byte, int) {
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].start != edits[j].start {
			return edits[i].start < edits[j].start
		}
		iz, jz := edits[i].end == edits[i].start, edits[j].end == edits[j].start
		if iz != jz {
			return iz
		}
		return edits[i].end > edits[j].end
	})
	var kept []edit
	last := -1
	for _, e := range edits {
		if e.start < last {
			continue
		}
		kept = append(kept, e)
		if e.end > last {
			last = e.end
		}
	}
	out := make([]byte, 0, len(src)+256)
	pos := 0
	for _, e := range kept {
		out = append(out, src[pos:e.start]...)
		out = append(out, e.text...)
		pos = e.end
	}
	out = append(out, src[pos:]...)
	return out, len(kept)
}

func regionOf(f *parsedFile, tok int) *regionInfo {
	var r *regionInfo
	for _, c := range f.regions {
		if c.firstTok <= tok {
			r = c
		}
	}
	return r
}

func localPackage(p *project, name string) bool {
	_, ok := p.pkgs[name]
	return ok
}

// pass runs the text rewrites that need no global bookkeeping.
func pass(p *project, f *parsedFile) []edit {
	var edits []edit
	toks := f.toks
	usesPackage := map[*regionInfo]map[string]bool{}
	for i, t := range toks {
		if t.kind != tokenIdent {
			continue
		}
		r := regionOf(f, i)
		if r == nil {
			continue
		}
		if t.text == "import" && i+1 < len(toks) && toks[i+1].kind == tokenString {
			v := stringLiteralValue(toks[i+1])
			if to, ok := importRenames[v]; ok && !localPackage(p, v) {
				edits = append(edits, edit{toks[i+1].start, toks[i+1].end, `"` + to + `"`})
			}
			continue
		}
		if i > 0 && toks[i-1].text == "." {
			continue
		}
		if i+2 < len(toks) && toks[i+1].text == "." && toks[i+2].kind == tokenIdent {
			if t.text == "str" {
				name := toks[i+2].text
				if to, ok := stringRenames[name]; ok {
					text := "string." + to
					if name == "eq" {
						text = "string.EqualityByByteValue"
					}
					edits = append(edits, edit{t.start, toks[i+2].end, text})
				}
				if name == "uneq" {
					edits = append(edits, edit{t.start, toks[i+2].end, "!string.EqualityByByteValue"})
				}
				continue
			}
			if builtinPackages[t.text] && !localPackage(p, t.text) {
				if usesPackage[r] == nil {
					usesPackage[r] = map[string]bool{}
				}
				usesPackage[r][t.text] = true
			}
		}
	}
	for i, t := range toks {
		if t.text == "str" && i+2 < len(toks) && toks[i+1].text == "." && (i == 0 || toks[i-1].text != ".") {
			if _, ok := stringRenames[toks[i+2].text]; ok || toks[i+2].text == "uneq" {
				if r := regionOf(f, i); r != nil {
					if usesPackage[r] == nil {
						usesPackage[r] = map[string]bool{}
					}
					usesPackage[r]["string"] = true
				}
			}
		}
	}
	for _, r := range f.regions {
		have := map[string]bool{}
		for _, im := range r.imports {
			have[strings.TrimPrefix(im.path, "sys/")] = true
		}
		var add []string
		for _, n := range sortedKeys(usesPackage[r]) {
			if !have[n] {
				add = append(add, n)
			}
		}
		if len(add) == 0 {
			continue
		}
		var b strings.Builder
		if len(r.imports) == 0 {
			b.WriteString("\n")
		}
		for _, n := range add {
			b.WriteString("\nimport \"sys/" + n + "\"")
		}
		edits = append(edits, edit{r.insertAt, r.insertAt, b.String()})
	}
	for _, fi := range f.funcs {
		edits = append(edits, f.stringEdits(p, fi)...)
	}
	return append(edits, qualifiedTypeEdits(p, f)...)
}

func (f *parsedFile) operandStart(end int) int {
	toks := f.toks
	p := end
	for p >= 0 {
		t := toks[p]
		switch {
		case t.kind == tokenIdent || t.kind == tokenString || t.kind == tokenNumber:
			if p >= 2 && toks[p-1].text == "." {
				p -= 2
				continue
			}
			return p
		case t.text == ")" || t.text == "]":
			q := f.match[p]
			if q < 0 {
				return -1
			}
			if q > 0 && (toks[q-1].kind == tokenIdent || toks[q-1].text == ")" || toks[q-1].text == "]") && !isKeyword(toks[q-1].text) {
				p = q - 1
				continue
			}
			if t.text == ")" {
				return q
			}
			return -1
		default:
			return -1
		}
	}
	return -1
}

func isKeyword(s string) bool {
	switch s {
	case "if", "for", "return", "else", "switch", "case", "var", "go", "goto":
		return true
	}
	return false
}

func (f *parsedFile) operandEnd(start int) int {
	toks := f.toks
	if start >= len(toks) {
		return -1
	}
	p := start
	t := toks[p]
	switch {
	case t.kind == tokenIdent && !isKeyword(t.text) || t.kind == tokenString || t.kind == tokenNumber:
	case t.text == "(":
		if f.match[p] < 0 {
			return -1
		}
		p = f.match[p]
	default:
		return -1
	}
	for p+1 < len(toks) {
		n := toks[p+1]
		switch {
		case n.text == "." && p+2 < len(toks) && toks[p+2].kind == tokenIdent:
			p += 2
		case (n.text == "(" || n.text == "[") && f.match[p+1] > 0 && n.line == toks[p].line:
			p = f.match[p+1]
		default:
			return p
		}
	}
	return p
}

func elementType(t string) string {
	if strings.HasPrefix(t, "[") {
		if i := strings.Index(t, "]"); i >= 0 {
			return t[i+1:]
		}
	}
	return ""
}

func (f *parsedFile) operandType(p *project, fi *funcInfo, sc map[string]string, start, end int) string {
	toks := f.toks
	lookup := func(name string) string {
		if t, ok := sc[name]; ok {
			return t
		}
		return p.pkg(fi.pkg).globals[name]
	}
	if start == end {
		t := toks[start]
		if t.kind == tokenString {
			return "str"
		}
		if t.kind == tokenIdent {
			return lookup(t.text)
		}
		return ""
	}
	if toks[start].kind == tokenIdent && toks[start+1].text == "(" && f.match[start+1] == end {
		if fn := p.pkg(fi.pkg).funcs[toks[start].text]; fn != nil && len(fn.resultTypes) == 1 {
			return fn.resultTypes[0]
		}
		return ""
	}
	if toks[start].kind == tokenIdent && toks[start+1].text == "[" && f.match[start+1] == end {
		return elementType(lookup(toks[start].text))
	}
	if end-start >= 2 && toks[start].kind == tokenIdent && toks[start+1].text == "." && localPackage(p, toks[start].text) {
		pk := p.pkgs[toks[start].text]
		name := toks[start+2].text
		if end == start+2 {
			return pk.globals[name]
		}
		if toks[start+3].text == "(" && f.match[start+3] == end {
			if fn := pk.funcs[name]; fn != nil && len(fn.resultTypes) == 1 {
				return fn.resultTypes[0]
			}
		}
	}
	return ""
}

func tightOperator(s string) bool {
	switch s {
	case "+", "-", "*", "/", "%", "!", ".", "<", ">", "<=", ">=", "==", "!=":
		return true
	}
	return false
}

func (f *parsedFile) text(start, end int) string {
	return string(f.src[f.toks[start].start:f.toks[end].end])
}

func (f *parsedFile) stringEdits(p *project, fi *funcInfo) []edit {
	var edits []edit
	toks := f.toks
	sc := f.bodyScope(fi)
	for k := fi.lbrace + 1; k < fi.rbrace; k++ {
		op := toks[k].text
		if toks[k].kind != tokenPunct || (op != "==" && op != "!=" && op != "+") {
			continue
		}
		ls := f.operandStart(k - 1)
		re := f.operandEnd(k + 1)
		if ls < fi.lbrace+1 || re < 0 || re >= fi.rbrace {
			continue
		}
		lt := f.operandType(p, fi, sc, ls, k-1)
		rt := f.operandType(p, fi, sc, k+1, re)
		if op == "+" {
			if ls > 0 && toks[ls-1].text == "+" {
				continue
			}
			ops := [][2]int{{ls, k - 1}}
			end := re
			ops = append(ops, [2]int{k + 1, re})
			isStr := lt == "str" || rt == "str"
			bad := toks[ls].kind == tokenNumber || toks[k+1].kind == tokenNumber
			for end+1 < len(toks) && toks[end+1].text == "+" {
				ne := f.operandEnd(end + 2)
				if ne < 0 {
					break
				}
				if f.operandType(p, fi, sc, end+2, ne) == "str" {
					isStr = true
				}
				if toks[end+2].kind == tokenNumber {
					bad = true
				}
				ops = append(ops, [2]int{end + 2, ne})
				end = ne
			}
			if !isStr || bad {
				continue
			}
			if ls > 0 && tightOperator(toks[ls-1].text) || end+1 < len(toks) && tightOperator(toks[end+1].text) {
				continue
			}
			text := f.text(ops[0][0], ops[0][1])
			for _, o := range ops[1:] {
				text = "string.Concatenation(" + text + ", " + f.text(o[0], o[1]) + ")"
			}
			edits = append(edits, edit{toks[ls].start, toks[end].end, text})
			continue
		}
		if lt != "str" && rt != "str" {
			continue
		}
		if ls > 0 && tightOperator(toks[ls-1].text) || re+1 < len(toks) && tightOperator(toks[re+1].text) {
			continue
		}
		text := "string.EqualityByByteValue(" + f.text(ls, k-1) + ", " + f.text(k+1, re) + ")"
		if op == "!=" {
			text = "!" + text
		}
		edits = append(edits, edit{toks[ls].start, toks[re].end, text})
	}
	return edits
}

// globalEdits rewrites the global statement at the top of every function.
func globalEdits(p *project, f *parsedFile) []edit {
	var edits []edit
	toks := f.toks
	for _, fi := range f.funcs {
		sc := f.bodyScope(fi)
		pk := p.pkg(fi.pkg)
		qualified := map[string]string{}
		for name, ip := range pk.imports {
			if !strings.HasPrefix(ip, "sys/") {
				qualified[name] = path.Base(ip)
			}
		}
		k := fi.lbrace + 1
		var old [][2]int
		for k < fi.rbrace && toks[k].text == "global" {
			s := k
			for k+1 < fi.rbrace && toks[k+1].line == toks[s].line {
				k++
			}
			old = append(old, [2]int{s, k})
			k++
		}
		bodyStart := k
		used := map[string]bool{}
		var stack []string
		for j := fi.lbrace + 1; j < fi.rbrace; j++ {
			t := toks[j]
			if t.kind == tokenPunct {
				switch t.text {
				case "(", "[", "{":
					stack = append(stack, t.text)
				case ")", "]", "}":
					if len(stack) > 0 {
						stack = stack[:len(stack)-1]
					}
				}
			}
			if j < bodyStart || t.kind != tokenIdent {
				continue
			}
			if toks[j-1].text == "." || toks[j-1].text == "goto" {
				continue
			}
			if j+1 < fi.rbrace && toks[j+1].text == ":" && len(stack) > 0 && stack[len(stack)-1] == "{" {
				continue
			}
			if _, local := sc[t.text]; local {
				continue
			}
			if j+2 < fi.rbrace && toks[j+1].text == "." && toks[j+2].kind == tokenIdent {
				if lp, ok := qualified[t.text]; ok {
					if other := p.pkgs[lp]; other != nil {
						if _, g := other.globals[toks[j+2].text]; g {
							used[t.text+"."+toks[j+2].text] = true
						}
					}
				}
			}
			if _, g := pk.globals[t.text]; g {
				used[t.text] = true
			}
		}
		for _, o := range old {
			start := toks[o[0]].start
			end := toks[o[1]].end
			back := start
			for back > 0 && (f.src[back-1] == ' ' || f.src[back-1] == '\t') {
				back--
			}
			if back > 0 && f.src[back-1] == '\n' {
				start = back
				for end < len(f.src) && (f.src[end] == ' ' || f.src[end] == '\t' || f.src[end] == '\r') {
					end++
				}
				if end < len(f.src) && f.src[end] == '\n' {
					end++
				}
			} else {
				start = back
			}
			edits = append(edits, edit{start, end, ""})
		}
		if len(used) == 0 {
			continue
		}
		indent := f.indentFor(fi, bodyStart)
		edits = append(edits, edit{toks[fi.lbrace].end, toks[fi.lbrace].end, "\n" + indent + "global " + strings.Join(sortedKeys(used), ", ")})
	}
	return edits
}

func (f *parsedFile) indentFor(fi *funcInfo, bodyStart int) string {
	lineIndent := func(off int) string {
		s := off
		for s > 0 && f.src[s-1] != '\n' {
			s--
		}
		e := s
		for e < len(f.src) && (f.src[e] == ' ' || f.src[e] == '\t') {
			e++
		}
		return string(f.src[s:e])
	}
	if bodyStart < fi.rbrace && f.toks[bodyStart].line != f.toks[fi.lbrace].line {
		return lineIndent(f.toks[bodyStart].start)
	}
	return lineIndent(f.toks[fi.nameTok].start) + "\t"
}

// qualifiedTypeEdits qualifies a type that the old compiler found in an
// imported package without naming the package.
func qualifiedTypeEdits(p *project, f *parsedFile) []edit {
	var edits []edit
	toks := f.toks
	for _, r := range f.regions {
		own := p.pkg(r.pkg)
		owner := map[string]string{}
		ambiguous := map[string]bool{}
		for name, ip := range own.imports {
			if strings.HasPrefix(ip, "sys/") || p.pkgs[path.Base(ip)] == nil {
				continue
			}
			for t := range p.pkgs[path.Base(ip)].types {
				if _, dup := owner[t]; dup {
					ambiguous[t] = true
				}
				owner[t] = name
			}
		}
		end := len(toks)
		for _, o := range f.regions {
			if o.firstTok > r.firstTok && o.firstTok < end {
				end = o.firstTok
			}
		}
		for i := r.firstTok; i < end; i++ {
			t := toks[i]
			pkg, ok := owner[t.text]
			if t.kind != tokenIdent || !ok || ambiguous[t.text] || own.types[t.text] {
				continue
			}
			if i > 0 && toks[i-1].text == "." || i+1 < len(toks) && (toks[i+1].text == "." || toks[i+1].text == ":") {
				continue
			}
			if _, isGlobal := own.globals[t.text]; isGlobal {
				continue
			}
			if _, isFunc := own.funcs[t.text]; isFunc {
				continue
			}
			if i > 0 && toks[i-1].line != t.line && i+1 < len(toks) && toks[i+1].line == t.line && (toks[i+1].kind == tokenIdent || toks[i+1].text == "[" || toks[i+1].text == "*") {
				continue
			}
			if i > 0 && (toks[i-1].text == "type" || toks[i-1].text == "func") {
				continue
			}
			edits = append(edits, edit{t.start, t.end, pkg + "." + t.text})
		}
	}
	return edits
}
