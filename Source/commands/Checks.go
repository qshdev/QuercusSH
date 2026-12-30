package commands

import (
	"fmt"

	"quercus/Source/parser"
	"quercus/Source/shell"
)

/*
	CHECKS: false = it was typed wrong, and the user knows it
*/

func hasArgs(sh *shell.Shell, cmd string, args []string) bool {
	if len(args) == 0 {
		sh.PrintUsage(cmd, "not enough arguments.")
		return false
	}
	return true
}

func knowsFlags(sh *shell.Shell, cmd string, flags []string, known ...string) bool {
	if f := parser.UnknownFlag(flags, known...); f != "" {
		sh.PrintUsage(cmd, fmt.Sprintf("unknown flag %q.", f))
		return false
	}
	return true
}
