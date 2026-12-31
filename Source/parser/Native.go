//go:build native && !windows

package parser

import (
	"quercus/Source/native"
)

/*
	RUST
*/

func EndsOpen(line string) bool { //ends with a slash
	return native.EndsOpen(line)
}

func IsRun(line string) bool {
	return native.IsRun(line)
}
