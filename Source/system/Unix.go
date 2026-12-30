//go:build !windows

package system

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"golang.org/x/sys/unix"
)

/*
	UNIX: linux, mac & android
*/

func PrepareTerminal() {} //colors always work here

func BecomeSh(args ...string) int { //qsh ends & sh takes its place
	for _, path := range []string{findSh(), "/bin/sh", "/system/bin/sh"} {
		_ = syscall.Exec(path, append([]string{"sh"}, args...), os.Environ()) //it only returns if it fails
	}
	return 127
}

func findSh() string {
	path, _ := exec.LookPath("sh")
	return path
}

func IsSessionLeader() bool { //true = nobody can wake us up
	id, err := unix.Getsid(0)
	return err == nil && id == os.Getpid()
}

func IgnoreStop() { //^Z does nothing
	signal.Ignore(syscall.SIGTSTP, syscall.SIGTTIN, syscall.SIGTTOU)
}
