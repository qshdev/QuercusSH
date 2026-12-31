package system

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

/*
	UPDATE
*/

const repo = "https://github.com/qshdev/QuercusSH"

func curl(args ...string) *exec.Cmd { //only safe pages
	return exec.Command("curl", append([]string{"--proto", "=https", "-fL"}, args...)...)
}

func LatestVersion() string {
	out, err := curl("-s", "--max-time", "5", repo+"/raw/main/Source/version.txt").Output()
	if err != nil {
		return ""
	}
	return "v" + strings.TrimSpace(string(out))
}

func Update(version, path string) error {
	folder, err := os.MkdirTemp(filepath.Dir(path), ".qsh")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)

	file := filepath.Join(folder, filepath.Base(path))
	name := "qsh-" + runtime.GOOS + "-" + runtime.GOARCH

	cmd := curl("-#", "--max-time", "600", "-o", file, repo+"/releases/download/"+version+"/"+name)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return errors.New("the download failed")
	}

	if err := os.Chmod(file, 0755); err != nil {
		return err
	}
	if VersionOf(file) != version {
		return errors.New("the downloaded file is not qsh " + version)
	}
	return Install(file, path)
}
