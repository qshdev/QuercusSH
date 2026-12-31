package shell

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/mod/semver"

	"quercus/Source/color"
	"quercus/Source/system"
)

/*
	INSTALL
*/

func (sh *Shell) Install() (ok bool) {
	exe, err := os.Executable()
	path, noHome := system.InstalledPath()
	if err != nil || noHome != nil || isInstalled(exe, path) {
		return true
	}

	version := "v" + sh.Version
	message := version + " is installed"

	if _, err := os.Stat(path); err == nil {
		old := system.VersionOf(path)
		if warn := checkVersion(version, old); warn != "" {
			sh.PrintWarn(warn)
			if !sh.Confirm() {
				return false
			}
		}
		if semver.IsValid(old) {
			message = old + " changed to " + version
		}
	}

	if err := system.Install(exe, path); err != nil {
		sh.PrintError(err)
		sh.Status = 0
		return true
	}

	fmt.Printf("%s: qsh %s\n", color.Paint(color.GREEN, "Done"), message)
	if !system.IsInstalled("qsh") {
		sh.PrintWarn("add " + filepath.Dir(path) + " to your PATH")
	}
	return true
}

func checkVersion(version, old string) (warn string) {
	switch {
	case !semver.IsValid(old):
		return "the qsh you already have has an unknown version"
	case semver.Compare(version, old) < 0:
		return "this is qsh " + version + " & you already have " + old
	}
	return ""
}

func isInstalled(exe, installed string) bool {
	me, err := os.Stat(exe)
	if err != nil {
		return false
	}

	inPath, _ := exec.LookPath("qsh")
	for _, path := range []string{installed, inPath} {
		if other, err := os.Stat(path); err == nil && os.SameFile(me, other) {
			return true
		}
	}

	mine, _ := os.ReadFile(exe)
	other, _ := os.ReadFile(installed)
	return bytes.Equal(mine, other)
}
