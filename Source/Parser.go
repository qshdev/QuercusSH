package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

/*

	PARSER & STRIP

*/

func valuate() string {
	comd = lineinput()
	parts := tokenize(comd)

	if len(parts) == 0 {
		return ""
	}

	recordHistory(comd) //record typed command

	name := strings.ToLower(parts[0])
	args := parts[1:]

	switch analyze(name) {
	case "exit", "quit":

	case "backdir", "..": //B
		backdir()

	case "cat", "showfile", "showall", "show": //C
		cat(args)

	case "cd", "chdir":
		cd(args)

	case "clear":
		clear()

	case "dt", "date": //D
		date()

	case "echo", "words": //E
		echo(args)

	case "editConfig":
		editConfig()

	case "exe", "execute", "runbin", "runbinfile", "bin":
		runbin1(args)
	case "./":
		runbin2(comd)

	case "g++", "clang++", "compcpp", "compilecpp", "c++": //G
		compilecpp(args)

	case "gcc", "clang", "compc", "compilec", "cc":
		compilec(args)

	case "help": //H
		help()

	case "typed", "history", "hist":
		history(args)

	case "hi":
		if User != "NOUSER" {
			fmt.Printf("Hello from Quercus, %s!\n", User)
		} else {
			fmt.Printf("Hello from Quercus!\n")
		}

	case "ls", "list": //L
		list(args)

	case "mkdir", "makedir": //M
		mkdir(args)

	case "nano", "edit", "openfile", "mod": //N
		nano(args)

	case "nvim", "neovim", "vim":
		nvim(args)

	case "open-history", "openhistory": //O
		openHistory()

	case "pwd", "whereami": //P
		pwd()
	case "reload": //R
		loadConfig()

	case "rm", "remove", "delete", "dl":
		remove(args)

	case "rnum":
		rnum(args)

	case "runpy", "python3", "python":
		runpy(args)

	case "resethistory", "reset-history":
		resetHistory()

	case "showinfo":
		showinfo()

	case "time", "tm": //T
		timecmd()

	case "whoami": //W
		fmt.Println(User)

	default:
		cmd := sysShell(comd)
		cmd.Stdout = os.Stdout
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				fmt.Printf("%sError%s: %q\n", RED, RESET, err)
			}
		}
	}
	return name
}
