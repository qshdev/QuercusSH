//go:build !native || windows

package commands

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"quercus/Source/color"
	"quercus/Source/config"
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

type counter struct {
	line   int
	middle bool //the last file had no \n at the end
}

func printLines(path string, count *counter) error { //cat -n
	file, err := os.Open(path)
	if err != nil {
		return err
	}

	defer file.Close()
	in := bufio.NewReader(file)
	out := bufio.NewWriter(os.Stdout)

	for {
		line, err := in.ReadString('\n')

		if line != "" {
			if !count.middle {
				count.line++
				fmt.Fprintf(out, "%6d\t", count.line)
			}
			_, _ = out.WriteString(line)
			count.middle = !strings.HasSuffix(line, "\n")
		}

		if err != nil {
			_ = out.Flush()
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

func readLines(path string, print bool) (total int, err error) { //history
	lines, err := config.ReadHistory(path)

	if print {
		out := bufio.NewWriter(os.Stdout)
		for i, line := range lines {
			fmt.Fprintf(out, " %d %s %s\n", i+1, color.Paint(color.GREEN, ">"), line)
		}
		_ = out.Flush()
	}
	return len(lines), err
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
	PROTECTED: root, home & current dir, links can't trick us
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
