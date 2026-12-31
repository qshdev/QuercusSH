//go:build !native || windows

package system

import (
	"os"
	"path/filepath"
	"strings"
)

/*
	PROGRAMS
*/

func Programs(start string) []string {
	var names []string

	for _, folder := range filepath.SplitList(os.Getenv("PATH")) {
		files, _ := os.ReadDir(folder)

		for _, file := range files {
			if name := file.Name(); strings.HasPrefix(name, start) && isProgram(folder, name) {
				names = append(names, withoutExe(name))
			}
		}
	}
	return names
}

func isProgram(folder, name string) bool {
	if IsWindows {
		return withoutExe(name) != name
	}

	info, err := os.Stat(filepath.Join(folder, name))
	return err == nil && info.Mode().IsRegular() && info.Mode()&0111 != 0
}

func withoutExe(name string) string { //without the ending
	if IsWindows {
		switch end := filepath.Ext(name); strings.ToLower(end) {
		case ".exe", ".cmd", ".bat", ".com":
			return strings.TrimSuffix(name, end)
		}
	}
	return name
}

/*
	FILES
*/

func Files(folder, start string) []string {
	var names []string
	files, _ := os.ReadDir(folder)

	for _, file := range files {
		name := file.Name()
		hidden := start == "" && strings.HasPrefix(name, ".")
		if hidden || !strings.HasPrefix(name, start) {
			continue
		}
		if isFolder(folder, file) {
			name += "/"
		}
		names = append(names, name)
	}
	return names
}

func isFolder(folder string, file os.DirEntry) bool {
	if file.Type()&os.ModeSymlink == 0 {
		return file.IsDir()
	}
	info, err := os.Stat(filepath.Join(folder, file.Name()))
	return err == nil && info.IsDir()
}
