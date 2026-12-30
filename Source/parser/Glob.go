//go:build !native || windows

package parser

import (
	"os"
	"path/filepath"
	"strings"
)

/*
	GLOB: *.txt -> a.txt, b.txt. In the pattern \* is only a *
*/

func findFiles(pattern string) []string { //nil = nothing found
	found := []string{""}

	for pattern != "" { //folder by folder
		var part, slash string
		part, slash, pattern = cutFolder(pattern)

		if _, err := filepath.Match(goSets(part), ""); err != nil { //bad pattern
			return nil
		}

		var next []string
		for _, base := range found {
			for _, name := range findPart(base, part) {
				next = append(next, base+name+slash)
			}
		}
		found = next
	}

	var files []string
	for _, file := range found {
		if _, err := os.Lstat(file); err == nil {
			files = append(files, file)
		}
	}
	return files
}

func cutFolder(pattern string) (part, slash, rest string) { //src/*.go -> src, /, *.go
	separators := "/"
	if !escapes {
		separators = `/\`
	}

	i := strings.IndexAny(pattern, separators)
	if i < 0 {
		return pattern, "", ""
	}
	return pattern[:i], pattern[i : i+1], pattern[i+1:]
}

func findPart(base, part string) []string {
	if name, ok := onlyText(part); ok {
		return []string{name}
	}

	dir := base
	if dir == "" {
		dir = "."
	}
	entries, _ := os.ReadDir(dir) //sorted

	var names []string
	for _, e := range entries {
		name := e.Name()
		if name[0] == '.' && part[0] != '.' { //* isn't for .git
			continue
		}
		if ok, _ := filepath.Match(goSets(part), name); ok {
			names = append(names, name)
		}
	}
	return names
}

func onlyText(part string) (text string, ok bool) { //false = it has * ? [
	for i := 0; i < len(part); i++ {
		if escapes && part[i] == '\\' && i+1 < len(part) {
			i++
		} else if strings.IndexByte("*?[", part[i]) >= 0 {
			return "", false
		}
		text += part[i : i+1]
	}
	return text, true
}

func goSets(part string) string { //go uses [^a], not [!a]
	out := ""
	for i := 0; i < len(part); i++ {
		if escapes && part[i] == '\\' && i+1 < len(part) {
			out += part[i : i+2]
			i++
		} else if strings.HasPrefix(part[i:], "[!") {
			out += "[^"
			i++
		} else {
			out += part[i : i+1]
		}
	}
	return out
}
