package main

import (
	"fmt"
	"sort"
	"strings"
)

/*
	ALIASES: from quercus.json
*/

func (sh *Shell) addAliases(line string) string { //ll && pwd -> ls -la && pwd
	out := ""

	for line != "" {
		step, op, rest := splitFirst(line)
		out += sh.changeAlias(step) + op
		line = rest
	}

	return out
}

func (sh *Shell) changeAlias(step string) string {
	words := strings.Fields(step)
	if len(words) == 0 {
		return step
	}

	text, ok := sh.aliases[words[0]]
	if !ok {
		return step
	}

	return strings.Replace(step, words[0], text, 1) //only the first word
}

func alias(sh *Shell, args []string) { //show them
	if len(args) > 0 {
		sh.printUsage("alias", "add it in your json, type editconfig.")
		return
	}

	names := []string{}
	for name := range sh.aliases {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		fmt.Printf("%s = %s\n", paint(GREEN, name), sh.aliases[name])
	}
}
