package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

const version = "0.3.0"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("qsh v" + version)
		return
	}

	sh := NewShell()
	go handleSignals(sh)

	if len(os.Args) > 2 && os.Args[1] == "-c" { //qsh -c "command"
		sh.runText(os.Args[2])
		os.Exit(sh.status)
	}

	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: qsh [-c command] [--version]")
		os.Exit(2)
	}

	sh.Run()
}

func handleSignals(sh *Shell) {
	signs := make(chan os.Signal, 1) //channel
	signal.Notify(signs, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)

	for s := range signs {
		if s == syscall.SIGQUIT { //^\ does nothing
			continue
		}
		if s == os.Interrupt && (sh.childOwnsInterrupt() || sh.interactive.Load()) {
			continue //only for the program
		}

		if sh.interactive.Load() {
			sh.editor.restore()
		}
		sh.goodbye("\n")
		os.Exit(0)
	}
}
