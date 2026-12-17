package main

import (
	"fmt"
	"strings"
	"os"
	"os/exec"
)

/*

	PARSER & STRIP

*/

func valuate() string {
	comd = lineinput()
	parts := strings.Fields(comd)

	if len(parts) == 0 {
		return ""
	}

	recordHistory(comd) //record typed command

	name := strings.ToLower(parts[0])
	args := parts[1:]

	switch analyze(name) {
		case "exit", "quit":

		case "backdir", "..":											//B
			backdir()

		case "cat", "showfile", "showall", "show":						//C
			cat(args)

		case "cd", "chdir":
			cd(args)

		case "clear":
			clear()

		case "dt", "date":												//D
			date()

		case "echo", "words":											//E
			echo(args)

		case "editConfig":
			editConfig()

		case "exe", "execute", "runbin", "runbinfile" , "bin":
			runbin1(args)
		case "./":
			runbin2(comd)

		case "g++", "clang++" ,"compcpp", "compilecpp":					//G
			compilecpp(args)

		case "gcc", "clang", "compc", "compilec":
			compilec(args)

		case "help":													//H
			help()

		case "typed", "history", "hist":
			history(args)

		case "hi":
			if User != "NOUSER" {
				fmt.Printf("Hello from Quercus, %s!\n", User)
			} else {
				fmt.Printf("Hello from Quercus!\n")
			}

		case "ls", "list":												//L
			list(args)

		case "mkdir", "makedir":										//M
			mkdir(args)

		case "nano", "edit", "openfile", "mod":							//N
			nano(args)

		case "nvim", "neovim", "vim":
			nvim(args)

		case "open-history", "openHistory":								//O
			openHistory()

		case "pwd", "whereami":											//P
			pwd()
		case "reload":													//R
			loadConfig()

		case "rm", "remove", "delete", "dl":
			remove(args)

		case "rnum":
			rnum(args)

		case "runpy","python3", "python":
			runpy(args)

		case "resetHistory", "reset-history":
			resetHistory()

		case "showinfo", "showInfo":
			showinfo()

		case "time", "tm":												//T
			timecmd()

		case "whoami":													//W
			fmt.Println(User)

		default:
			cmd := exec.Command("sh", "-c", comd) //System command
			cmd.Stdout = os.Stdout
			cmd.Stdin = os.Stdin
			cmd.Stderr = os.Stderr
			_ = cmd.Run()
	}
	return name
}

func analyze(name string) string { //for ./bin (before you need to write ./ bin with a space between)
	if strings.HasPrefix(name, "./") {
		return "./"
	}

	return name
}
