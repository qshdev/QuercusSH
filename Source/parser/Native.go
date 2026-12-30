//go:build native && !windows

package parser

import (
	"quercus/Source/native"
)

/*
	RUST version of Extend.go
*/

type Script = native.Script

func OpenScript(line string) *Script { //nil = it doesn't end in \
	return native.OpenScript(line)
}
