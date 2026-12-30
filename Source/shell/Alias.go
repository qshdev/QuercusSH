package shell

import (
	"strings"

	"quercus/Source/parser"
)

/*
	ALIASES: from quercus.json
*/

func (sh *Shell) replaceAliases(line string) string { //ll && pwd -> ls -la && pwd
	out := ""

	for line != "" {
		step, op, rest := parser.SplitFirst(line)
		out += sh.replaceAlias(step) + op
		line = rest
	}

	return out
}

func (sh *Shell) replaceAlias(step string) string {
	words := strings.Fields(step)
	if len(words) == 0 {
		return step
	}

	text, ok := sh.Aliases[words[0]]
	if !ok {
		return step
	}

	return strings.Replace(step, words[0], text, 1) //only the first word
}
