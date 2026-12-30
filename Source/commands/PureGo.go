//go:build !native || windows

package commands

import (
	"bufio"
	"io"
	"os"
	"path/filepath"

	"quercus/Source/color"
)

/*
	GO version of Native.go, for systems without c & rust
*/

func printContent(path string) error { //piece by piece, big files are ok
	file, err := os.Open(path)
	if err != nil {
		return err
	}

	defer file.Close()
	_, err = io.Copy(os.Stdout, file)
	return err
}

func printDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	out := bufio.NewWriter(os.Stdout) //less writes = more speed

	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue //skip now
		}

		name := e.Name() //file -- no color
		if e.IsDir() {
			name = color.Paint(color.BLUE, name+"/") //folder -- blue
		}
		_, _ = out.WriteString(fileLine(info, name))
	}

	return out.Flush()
}

func removePath(path string) error {
	return os.RemoveAll(path)
}

/*
	PROTECTED: root, home & current dir. We compare the real folder, so links can't trick us
*/

func isProtected(path string) bool {
	if path == "" {
		return true
	}

	target, err := os.Lstat(filepath.Clean(path)) //link/ is the link
	if err != nil {
		return false //it doesn't exist
	}

	home, _ := os.UserHomeDir()
	wd, _ := os.Getwd()

	for _, dir := range []string{home, wd} {
		real, _ := filepath.EvalSymlinks(dir)
		if isInside(dir, target) || isInside(real, target) {
			return true
		}
	}
	return false
}

func isInside(dir string, target os.FileInfo) bool { //look at dir & its parents
	for dir != "" {
		if info, err := os.Stat(dir); err == nil && os.SameFile(info, target) {
			return true
		}

		parent := filepath.Dir(dir)
		if parent == dir { //the root is its own parent
			return false
		}
		dir = parent
	}
	return false
}
