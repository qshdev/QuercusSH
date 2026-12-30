package main

import (
	"fmt"
	"os"

	"quercus/Source/color"
	"quercus/Source/commands"
	"quercus/Source/shell"
	"quercus/Source/terminal"
)

const version = "0.3.1"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("qsh v" + version)
		return
	}

	if !terminal.IsOutput() {
		color.Disable()
	}

	sh := shell.New(version, commands.All())
	sh.HandleSignals()

	if len(os.Args) > 2 && os.Args[1] == "-c" { //qsh -c "command"
		sh.RunText(os.Args[2])
		os.Exit(sh.Status)
	}

	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: qsh [-c command] [--version]")
		os.Exit(2)
	}

	sh.Run()
}
