//go:build !native || windows

package commands

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ncruces/go-strftime"

	"quercus/Source/color"
	"quercus/Source/config"
	"quercus/Source/system"
)

/*
	GO
*/

func printContent(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}

	defer file.Close()
	if info, err := file.Stat(); err == nil && info.IsDir() {
		return &os.PathError{Op: "read", Path: path, Err: syscall.EISDIR}
	}

	_, err = io.Copy(os.Stdout, file)
	return err
}

type counter struct {
	line   int
	middle bool
}

func printLines(path string, count *counter) error { //with numbers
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
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func readLines(path string, print bool) (total int, err error) {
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

func printList(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		fmt.Print(fileLine(info, path))
		return nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	out := bufio.NewWriter(os.Stdout)

	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue //skip now
		}

		name := e.Name() //file without color
		if e.IsDir() {
			name = color.Paint(color.BLUE, name+"/") //folder in blue
		}
		_, _ = out.WriteString(fileLine(info, name))
	}

	return out.Flush()
}

func fileLine(info os.FileInfo, name string) string { //size & date & name
	units := []string{"b", "kb", "mb", "gb"}
	size, unit := info.Size(), 0
	for size >= 1024 && unit < 3 {
		size /= 1024
		unit++
	}

	date := system.LocalTime(info.ModTime()).Format("Jan 15:04")
	return fmt.Sprintf("%d%s %s %s\n", size, units[unit], date, name)
}

func printDate(format string) {
	fmt.Println(strftime.Format(format, system.LocalTime(time.Now())))
}

func makeDir(path string, parents bool) error {
	if parents {
		return os.MkdirAll(path, 0755)
	}
	return os.Mkdir(path, 0755)
}

func removePath(path string) error {
	return os.RemoveAll(path)
}

/*
	PROTECTED
*/

func isProtected(path string) bool {
	if path == "" {
		return true
	}

	target, err := os.Lstat(filepath.Clean(path))
	if err != nil {
		return false
	}

	wd, _ := os.Getwd()

	for _, dir := range []string{system.HomeDir(), wd} {
		real, _ := filepath.EvalSymlinks(dir)
		if isInside(dir, target) || isInside(real, target) {
			return true
		}
	}
	return false
}

func isInside(dir string, target os.FileInfo) bool {
	for dir != "" {
		if info, err := os.Stat(dir); err == nil && os.SameFile(info, target) {
			return true
		}

		parent := filepath.Dir(dir)
		if parent == dir { //the root
			return false
		}
		dir = parent
	}
	return false
}
