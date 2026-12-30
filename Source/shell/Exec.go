package shell

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"

	"quercus/Source/system"
)

const (
	notFound    = 127
	interrupted = 130
)

func (sh *Shell) runQuiet(cmd *exec.Cmd) error { //run & save the status
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	if cmd.Stdout == nil {
		cmd.Stdout = os.Stdout
	}

	sh.childRunning.Store(true)
	err := cmd.Run()
	sh.childEnded.Store(time.Now().UnixNano())
	sh.childRunning.Store(false)

	sh.Status = exitCode(err)

	if sh.Status == interrupted { //after ^C
		sh.interrupted = true
		fmt.Println()
	}

	return err
}

func (sh *Shell) run(cmd *exec.Cmd) {
	err := sh.runQuiet(cmd)

	if sh.Status == notFound && cmd.ProcessState == nil { //it never started
		sh.PrintError(err)
		sh.Status = notFound
	}
}

func (sh *Shell) RunProgram(name string, args ...string) {
	sh.run(exec.Command(name, args...))
}

func (sh *Shell) runSystem(line string) {
	sh.run(system.Command(line))
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return notFound
	}

	if wait, ok := exitErr.Sys().(syscall.WaitStatus); ok && wait.Signaled() { //killed, ^C = 130
		return 128 + int(wait.Signal())
	}

	code := exitErr.ExitCode()
	if uint32(code) == 0xC000013A { //^C in windows
		return interrupted
	}
	return code
}

func (sh *Shell) childOwnsInterrupt() bool { //^C isn't for qsh
	if sh.childRunning.Load() {
		return true
	}

	ended := time.Unix(0, sh.childEnded.Load())
	return time.Since(ended) < 100*time.Millisecond //it just ended
}
