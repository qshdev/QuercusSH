package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

const notFound = 127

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

	sh.status = exitCode(err)

	if sh.status == 130 { //after ^C
		sh.interrupted = true
		fmt.Println()
	}

	return err
}

func (sh *Shell) run(cmd *exec.Cmd) {
	err := sh.runQuiet(cmd)

	if sh.status == notFound && cmd.ProcessState == nil { //it never started
		sh.printError(err)
		sh.status = notFound
	}
}

func (sh *Shell) runProgram(name string, args ...string) {
	sh.run(exec.Command(name, args...))
}

func (sh *Shell) runSystem(line string) {
	sh.run(systemShell(line))
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return notFound
	}

	code := exitErr.ExitCode()

	switch {
	case exitErr.Error() == "signal: interrupt" || uint32(code) == 0xC000013A: //^C, the last is windows
		return 130
	case code < 0: //killed
		return 1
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

func systemShell(command string) *exec.Cmd { //sh, pwsh or cmd
	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath("pwsh"); err == nil {
			return exec.Command("pwsh", "-NoProfile", "-Command", command) //pwsh 7
		}

		if _, err := exec.LookPath("powershell"); err == nil {
			return exec.Command("powershell", "-NoProfile", "-Command", command) //win pwsh 5.1
		}

		return exec.Command("cmd", "/C", command)
	}

	return exec.Command("sh", "-c", command) //unix, mac ...
}

func firstInstalled(names ...string) string {
	for _, n := range names {
		if _, err := exec.LookPath(n); err == nil {
			return n
		}
	}
	return names[0]
}
