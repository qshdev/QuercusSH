package main

import (
	"regexp"
	"strconv"
	"strings"
)

/*
	OPERATORS: && || ; | < > &
*/

func plainChars(line string) []bool { //true = out of quotes, \ and ( )
	plain := make([]bool, len(line))
	var quote byte
	depth := 0

	for i := 0; i < len(line); i++ {
		c := line[i]

		switch {
		case escapes && c == '\\' && quote != '\'':
			i++ //skip the escaped one
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"' || c == '`':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			if depth > 0 {
				depth--
			}
		default:
			plain[i] = depth == 0
		}
	}

	return plain
}

func splitFirst(line string) (first, op, rest string) { //cut in the first && || ;
	plain := plainChars(line)

	for i := range plain {
		if !plain[i] {
			continue
		}

		if line[i] == ';' {
			return line[:i], ";", line[i+1:]
		}

		if two := line[i:min(i+2, len(line))]; two == "&&" || two == "||" {
			return line[:i], two, line[i+2:]
		}
	}

	return line, "", ""
}

func hasPipes(step string) bool { //| < > &
	for i, ok := range plainChars(step) {
		if ok && strings.IndexByte("|<>&", step[i]) >= 0 {
			return true
		}
	}

	return false
}

func stripComment(line string) string { //ls #this part
	for i, ok := range plainChars(line) {
		if ok && line[i] == '#' && (i == 0 || strings.IndexByte(" \t;|&", line[i-1]) >= 0) {
			return line[:i]
		}
	}

	return line
}

/*
	COMPOUND: for, if ... they use ; inside, don't cut them
*/

var compoundWords = map[string]bool{
	"for": true, "while": true, "until": true, "if": true, "case": true, "select": true,
	"function": true, "{": true, "[[": true,

	"set": true, "source": true, ".": true, "eval": true, "trap": true, "exec": true, //they change sh
	"shopt": true, "umask": true, "ulimit": true, "readonly": true, "local": true, "read": true, "shift": true,
}

var functionStart = regexp.MustCompile(`^\s*\w+\s*\(\s*\)`) //hello() {

func isCompound(step string) bool {
	if functionStart.MatchString(step) || compoundWords[firstWord(step)] {
		return true
	}

	for i, ok := range plainChars(step) { //ls | while ...
		if ok && (step[i] == '|' || step[i] == '&') && compoundWords[firstWord(step[i+1:])] {
			return true
		}
	}

	return false
}

func firstWord(s string) string {
	for _, w := range strings.Fields(s) {
		if w != "!" && w != "time" {
			return w
		}
	}
	return ""
}

func assignment(w string) (name, value string, ok bool) { //NAME=value
	name, value, ok = strings.Cut(w, "=")
	return name, value, ok && isName(name)
}

func onlyAssignments(words []string) bool {
	for _, w := range words {
		if _, _, ok := assignment(w); !ok {
			return false
		}
	}
	return len(words) > 0
}

/*
	FLAGS
*/

func splitFlags(args []string) (flags []string, pos []string) { //separate flags from normal args
	for i, a := range args { //walk every arg
		if a == "--" { //the rest is normal
			return flags, append(pos, args[i+1:]...)
		}

		if strings.HasPrefix(a, "-") && len(a) > 1 { //looks like a flag
			if _, err := strconv.Atoi(a); err == nil { //negative isn't a flag
				pos = append(pos, a)
				continue
			}

			if strings.HasPrefix(a, "--") { //long flag: keep as is
				flags = append(flags, a)
				continue
			}

			for _, ch := range a[1:] { //-la -> -l, -a
				flags = append(flags, "-"+string(ch))
			}

			continue
		}

		pos = append(pos, a) //normal arg
	}

	return flags, pos
}

func hasFlag(flags []string, f string) bool { //true if f is in list
	for _, x := range flags { //wlk flags
		if x == f {
			return true
		}
	}
	return false
}

func unknownFlag(flags []string, known ...string) string { //"" = all ok
	for _, f := range flags {
		if !hasFlag(known, f) {
			return f
		}
	}
	return ""
}
