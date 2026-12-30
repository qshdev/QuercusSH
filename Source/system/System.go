package system

import (
	"os"
	"os/exec"
	"os/user"
	"runtime"
)

/*
	SYSTEM: what changes in every system
*/

const IsWindows = runtime.GOOS == "windows"

func HomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "~"
	}
	return home
}

func UserName() string { //"" if the enviroment has no user
	name := "USER"
	if IsWindows {
		name = "USERNAME"
	}

	if name := os.Getenv(name); name != "" {
		return name
	}

	me, err := user.Current() //nobody told us
	if err != nil {
		return ""
	}
	return me.Username
}

func Command(line string) *exec.Cmd { //sh, pwsh or cmd
	if IsWindows {
		if IsInstalled("pwsh") {
			return exec.Command("pwsh", "-NoProfile", "-Command", line) //pwsh 7
		}

		if IsInstalled("powershell") {
			return exec.Command("powershell", "-NoProfile", "-Command", line) //win pwsh 5.1
		}

		return exec.Command("cmd", "/C", line)
	}

	return exec.Command("sh", "-c", line) //unix, mac ...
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
