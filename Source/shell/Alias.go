package shell

import (
	"slices"

	"quercus/Source/parser"
)

/*
	ALIASES: from quercus.json
*/

func (sh *Shell) replaceAliases(line string) string { //ll && pwd -> ls -la && pwd
	steps, err := parser.Split(line)
	if err != nil {
		return line
	}

	for _, step := range slices.Backward(steps) { //from the end, the start doesn't move
		name := step.Name()
		if text, ok := sh.Aliases[name]; ok {
			at := step.Start + len(step.Before)
			line = line[:at] + step.Rename(text) + line[at+len(step.Command):]
		}
	}

	return line
}
