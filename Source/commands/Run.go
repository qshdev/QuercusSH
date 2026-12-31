package commands

import (
	"strings"

	"quercus/Source/shell"
	"quercus/Source/system"
)

/*
	RUN
*/

type run = func(sh *shell.Shell, args []string)

func program(names ...string) run {
	return func(sh *shell.Shell, args []string) {
		sh.RunProgram(system.FirstInstalled(names...), args...)
	}
}

func compiler(names ...string) run {
	return func(sh *shell.Shell, args []string) {
		if hasArgs(sh, names[0], args) {
			program(names...)(sh, args)
		}
	}
}

func runbin(sh *shell.Shell, args []string) {
	if !hasArgs(sh, "runbin", args) {
		return
	}

	bin := args[0]
	if !strings.ContainsAny(bin, `/\`) {
		bin = "./" + bin
	}

	sh.RunProgram(bin, args[1:]...)
}

func extend(sh *shell.Shell, _ []string) {
	sh.Extend("")
}
