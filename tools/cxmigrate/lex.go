package main

import "strings"

type tokenKind int

const (
	tokenIdent tokenKind = iota
	tokenNumber
	tokenString
	tokenPunct
)

type token struct {
	kind  tokenKind
	text  string
	start int
	end   int
	line  int
}

var twoCharPunct = map[string]bool{
	":=": true, "==": true, "!=": true, "<=": true, ">=": true, "&&": true,
	"||": true, "++": true, "--": true, "+=": true, "-=": true, "*=": true,
	"/=": true, "<<": true, ">>": true,
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// tokenize splits CX source into tokens and drops comments and white space.
func tokenize(src []byte) []token {
	var toks []token
	line := 1
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				if src[i] == '\n' {
					line++
				}
				i++
			}
			i += 2
		case c == '"' || c == '`':
			start := i
			startLine := line
			i++
			for i < len(src) && src[i] != c {
				if src[i] == '\\' && c == '"' {
					i++
				}
				if i < len(src) && src[i] == '\n' {
					line++
				}
				i++
			}
			i++
			if i > len(src) {
				i = len(src)
			}
			toks = append(toks, token{tokenString, string(src[start:i]), start, i, startLine})
		case isIdentStart(c):
			start := i
			for i < len(src) && (isIdentStart(src[i]) || isDigit(src[i])) {
				i++
			}
			toks = append(toks, token{tokenIdent, string(src[start:i]), start, i, line})
		case isDigit(c):
			start := i
			for i < len(src) && (isIdentStart(src[i]) || isDigit(src[i]) || src[i] == '.') {
				i++
			}
			toks = append(toks, token{tokenNumber, string(src[start:i]), start, i, line})
		default:
			start := i
			if i+1 < len(src) && twoCharPunct[string(src[i:i+2])] {
				i += 2
			} else {
				i++
			}
			toks = append(toks, token{tokenPunct, string(src[start:i]), start, i, line})
		}
	}
	return toks
}

// bracketMatch returns, for each bracket token, the index of its partner or -1.
func bracketMatch(toks []token) []int {
	match := make([]int, len(toks))
	for i := range match {
		match[i] = -1
	}
	var stack []int
	for i, t := range toks {
		if t.kind != tokenPunct {
			continue
		}
		switch t.text {
		case "(", "[", "{":
			stack = append(stack, i)
		case ")", "]", "}":
			if len(stack) > 0 {
				j := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				match[i], match[j] = j, i
			}
		}
	}
	return match
}

func stringLiteralValue(t token) string {
	return strings.Trim(t.text, "\"`")
}
