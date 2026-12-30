package parser

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

/*
	NAMES: NAME=value
*/

func Assignment(w string) (name, value string, ok bool) {
	name, value, ok = strings.Cut(w, "=")
	return name, value, ok && IsName(name)
}

func IsName(s string) bool { //a-z A-Z _ 0-9
	return syntax.ValidName(s)
}
