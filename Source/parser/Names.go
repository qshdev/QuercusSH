package parser

import (
	"strings"
)

/*
	NAMES: NAME=value
*/

func Assignment(w string) (name, value string, ok bool) { //NAME=value
	name, value, ok = strings.Cut(w, "=")
	return name, value, ok && IsName(name)
}

func OnlyAssignments(words []string) bool {
	for _, w := range words {
		if _, _, ok := Assignment(w); !ok {
			return false
		}
	}
	return len(words) > 0
}

func IsName(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isNameChar(s[i], i == 0) {
			return false
		}
	}
	return s != ""
}

func isNameChar(c byte, first bool) bool { //a-z A-Z _ 0-9
	letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
	return letter || isDigit(c) && !first
}
