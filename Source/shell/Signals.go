package shell

import (
	"os"
	"os/signal"
	"syscall"
)

/*
	SIGNALS: ^C is for the running program, not for qsh
*/

func (sh *Shell) HandleSignals() {
	signs := make(chan os.Signal, 1) //channel
	signal.Notify(signs, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	go sh.waitSignals(signs) //while qsh works
}

func (sh *Shell) waitSignals(signs chan os.Signal) {
	for s := range signs {
		if s == syscall.SIGQUIT { //^\ does nothing
			continue
		}
		if s == os.Interrupt && (sh.childOwnsInterrupt() || sh.interactive.Load()) {
			continue //only for the program
		}

		if sh.interactive.Load() {
			sh.editor.Restore()
		}
		sh.goodbye("\n")
		os.Exit(0)
	}
}
