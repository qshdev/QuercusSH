package commands

import (
	"strings"

	"quercus/Source/shell"
	"quercus/Source/system"
)

/*
	Commands that compile or run programs
*/

func compilec(sh *shell.Shell, args []string) { //Turn file.c to binary
	if len(args) == 0 {
		sh.PrintUsage("gcc", "not enough arguments.")
		return
	}

	sh.RunProgram(system.FirstInstalled("gcc", "clang"), args...) //Powered with gcc
}

func compilecpp(sh *shell.Shell, args []string) { //Turn file.cpp to binary
	if len(args) == 0 {
		sh.PrintUsage("g++", "not enough arguments.")
		return
	}

	sh.RunProgram(system.FirstInstalled("g++", "clang++"), args...) //Powered with g++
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

func runpy(sh *shell.Shell, args []string) { //Execute a file.py with python3
	sh.RunProgram(system.FirstInstalled("python3", "python"), args...)
}
