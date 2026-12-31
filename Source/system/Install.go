package system

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

/*
	INSTALL
*/

func InstalledPath() (string, error) {
	home, err := os.UserHomeDir()
	name := "qsh"
	if IsWindows {
		name = "qsh.exe"
	}
	return filepath.Join(home, ".local", "bin", name), err
}

func VersionOf(path string) string {
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()

	out, _ := exec.CommandContext(ctx, path, "--version").Output()
	version, _ := strings.CutPrefix(strings.TrimSpace(string(out)), "qsh ")
	return version
}

func Install(from, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	content, err := os.ReadFile(from)
	if err != nil {
		return err
	}

	fresh := path + ".new"
	defer os.Remove(fresh)
	_ = os.Remove(fresh)
	if err := os.WriteFile(fresh, content, 0755); err != nil {
		return err
	}

	if IsWindows { //an open program can only change its name
		_ = os.Remove(path + ".old")
		_ = os.Rename(path, path+".old")
	}
	if err := os.Rename(fresh, path); err != nil {
		if IsWindows {
			_ = os.Rename(path+".old", path)
		}
		return err
	}
	return linkInTermux(path)
}

func linkInTermux(path string) error { //chsh only looks there
	prefix := termuxPrefix()
	if prefix == "" {
		return nil
	}

	link := filepath.Join(prefix, "bin", "qsh")
	if now, _ := os.Readlink(link); now == path || link == path {
		return nil
	}

	_ = os.Remove(link)
	return os.Symlink(path, link)
}
