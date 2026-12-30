//go:build windows

package system

import (
	"errors"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows"
)

/*
	WINDOWS: the same names of Unix.go & Profile.go
*/

func PrepareTerminal() { //old consoles need this to show colors
	for _, file := range []*os.File{os.Stdout, os.Stderr} {
		var mode uint32
		console := windows.Handle(file.Fd())

		if windows.GetConsoleMode(console, &mode) == nil {
			_ = windows.SetConsoleMode(console, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
		}
	}
}

func BecomeSh(args ...string) int { //here sh is powershell
	if len(args) < 2 || args[0] != "-c" {
		return 127
	}

	cmd := Command(strings.Join(args[1:], " "))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	var failed *exec.ExitError
	err := cmd.Run()
	if errors.As(err, &failed) {
		return failed.ExitCode()
	}
	if err != nil {
		return 127
	}
	return 0
}

func IsSessionLeader() bool { return false }
func IgnoreStop()           {}
func LoadProfile()          {} //windows has no profiles
func AnswerProfile()        {}
