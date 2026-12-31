package shell

import (
	"maps"
	"slices"
	"strings"

	"quercus/Source/system"
)

/*
	COMPLETE
*/

func (sh *Shell) complete(line string) (start int, options []string) {
	start = strings.LastIndexAny(line, "|&;(") + 1 //only the last command
	start += len(line[start:]) - len(strings.TrimLeft(line[start:], " "))
	word := line[start:]

	if word == "" || strings.ContainsAny(word, ` /\`) {
		return start, nil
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
	return start, options
}

func isSimple(name string) bool {
	for _, c := range name {
		if c <= ' ' || c == 0x7f || strings.ContainsRune("\"'`\\$&|;<>()*?!#~", c) {
			return false
		}
	}
	return true
}
