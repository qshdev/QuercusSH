package shell

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"quercus/Source/parser"
	"quercus/Source/system"
)

/*
	COMPLETE
*/

func (sh *Shell) complete(line string) (before string, options []string) {
	start, word, first := parser.LastWord(line)
	before, word = line[:start], filepath.ToSlash(word)

	if first && !strings.Contains(word, "/") {
		return before, sh.findCommands(word)
	}
	folder, options := findFiles(word, strings.HasPrefix(line[start:], "~"))
	return before + folder, options
}

func (sh *Shell) findCommands(word string) (options []string) {
	if word == "" {
		return nil
	}

	ours := slices.Collect(maps.Keys(sh.lookup))
	ours = slices.AppendSeq(ours, maps.Keys(sh.Aliases))

	for _, names := range [][]string{ours, system.Programs(word)} {
		slices.Sort(names)
		for _, name := range names {
			if strings.HasPrefix(name, word) && isSimple(name) && !slices.Contains(options, name) {
				options = append(options, name)
			}
		}
	}
	return options
}

func findFiles(word string, home bool) (folder string, options []string) {
	cut := strings.LastIndex(word, "/") + 1
	folder, start := word[:cut], word[cut:]

	real, shown := folder, quotePath(folder)
	if rest, ok := strings.CutPrefix(folder, "~/"); ok && home {
		real, shown = system.HomeDir()+"/"+rest, "~/"+quotePath(rest)
	}
	if folder == "" {
		real = "."
	}

	names := system.Files(real, start)
	slices.Sort(names)
	for _, name := range names {
		if !isPrintable(name) {
			continue
		}
		name = quotePath(name)
		if folder == "" {
			name = notFlag(name)
		}
		options = append(options, name)
	}
	return notFlag(shown), options
}

/*
	NAMES
*/

func isSimple(name string) bool { //works without quotes
	for _, c := range name {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && !unicode.IsMark(c) && !strings.ContainsRune("._-+:%", c) {
			return false
		}
	}
	return true
}

func isPrintable(name string) bool { //strange letters can trick you
	for _, c := range name {
		if !unicode.IsPrint(c) {
			return false
		}
	}
	return utf8.ValidString(name)
}

func quotePath(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if !isSimple(part) {
			parts[i] = quote(part)
		}
	}
	return strings.Join(parts, "/")
}

func notFlag(path string) string {
	if strings.HasPrefix(path, "-") || system.IsWindows && strings.HasPrefix(path, "'") {
		return "./" + path
	}
	return path
}
