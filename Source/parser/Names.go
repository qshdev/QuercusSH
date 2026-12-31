package parser

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

/*
	NAMES
*/

func Assignment(w string) (name, value string, ok bool) {
	name, value, ok = strings.Cut(w, "=")
	return name, value, ok && IsName(name)
}

func IsName(s string) bool {
	return syntax.ValidName(s)
}
