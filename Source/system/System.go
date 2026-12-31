package system

import (
	"os"
	"os/exec"
	"os/user"
	"runtime"
)

/*
	SYSTEM
*/

const IsWindows = runtime.GOOS == "windows"

func HomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "~"
	}
	return home
}

func termuxPrefix() string { //only in android
	if os.Getenv("TERMUX_VERSION") == "" {
		return ""
	}
	return os.Getenv("PREFIX")
}

func UserName() string {
	name := "USER"
	if IsWindows {
		name = "USERNAME"
	}

	if name := os.Getenv(name); name != "" {
		return name
	}

	me, err := user.Current()
	if err != nil {
		return ""
	}
	return me.Username
}

func Command(line string) *exec.Cmd {
	if IsWindows {
		if IsInstalled("pwsh") {
			return exec.Command("pwsh", "-NoProfile", "-Command", line) //new powershell
		}

		if IsInstalled("powershell") {
			return exec.Command("powershell", "-NoProfile", "-Command", line) //old powershell
		}

		return exec.Command("cmd", "/C", line)
	}

	return exec.Command("sh", "-c", line) //unix & mac
}

func IsInstalled(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func FirstInstalled(names ...string) string {
	for _, n := range names {
		if IsInstalled(n) {
			return n
		}
	}
	return names[0]
}
