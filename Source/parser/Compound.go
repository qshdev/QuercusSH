//go:build !native || windows

package parser

import (
	"regexp"
	"strings"
)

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

func IsCompound(step string) bool {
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
