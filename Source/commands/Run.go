package commands

import (
	"strings"

	"quercus/Source/parser"
	"quercus/Source/shell"
	"quercus/Source/system"
)

/*
	Commands that compile or run programs
*/

type run = func(sh *shell.Shell, args []string)

func program(names ...string) run { //the first installed
	return func(sh *shell.Shell, args []string) {
		sh.RunProgram(system.FirstInstalled(names...), args...)
	}
}

func compiler(names ...string) run { //the same, but it needs a file
	return func(sh *shell.Shell, args []string) {
		if hasArgs(sh, names[0], args) {
			program(names...)(sh, args)
		}
	}
}

func runbin(sh *shell.Shell, args []string) { //example: runbin binary
	if len(args) == 0 {
		sh.PrintUsage("runbin", "missing file.")
		return
	}

	bin := args[0]
	if !strings.ContainsAny(bin, `/\`) { //here, not in PATH
		bin = "./" + bin
	}

	sh.RunProgram(bin, args[1:]...)
}

func extend(sh *shell.Shell, _ []string) { //many lines, until run
	sh.Extend(parser.OpenScript(`\`))
}
