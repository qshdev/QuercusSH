package main

import (
	"strings"
)

/*
	Commands that compile or run programs
*/

func compilec(sh *Shell, args []string) { //Turn file.c to binary
	if len(args) == 0 {
		sh.printUsage("gcc", "not enough arguments.")
		return
	}

	sh.runProgram(firstInstalled("gcc", "clang"), args...) //Powered with gcc
}

func compilecpp(sh *Shell, args []string) { //Turn file.cpp to binary
	if len(args) == 0 {
		sh.printUsage("g++", "not enough arguments.")
		return
	}

	sh.runProgram(firstInstalled("g++", "clang++"), args...) //Powered with g++
}

func runbin(sh *Shell, args []string) { //example: runbin binary
	if len(args) == 0 {
		sh.printUsage("runbin", "missing file.")
		return
	}

	bin := args[0]
	if !strings.ContainsAny(bin, `/\`) { //here, not in PATH
		bin = "./" + bin
	}

	sh.runProgram(bin, args[1:]...)
}

func runpy(sh *Shell, args []string) { //Execute a file.py with python3
	sh.runProgram(firstInstalled("python3", "python"), args...)
}
