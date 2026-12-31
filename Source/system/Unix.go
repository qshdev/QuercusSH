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
	UNIX
*/

func PrepareTerminal() {}

func BecomeSh(args ...string) int { //qsh ends here
	for _, path := range []string{findSh(), "/bin/sh", "/system/bin/sh"} {
		_ = syscall.Exec(path, append([]string{"sh"}, args...), os.Environ())
	}
	return 127
}

func findSh() string {
	path, _ := exec.LookPath("sh")
	return path
}

func IsSessionLeader() bool {
	id, err := unix.Getsid(0)
	return err == nil && id == os.Getpid()
}

func IgnoreStop() { //do not stop
	signal.Ignore(syscall.SIGTSTP, syscall.SIGTTIN, syscall.SIGTTOU)
}
