package commands

import (
	"fmt"
	"sort"

	"quercus/Source/color"
	"quercus/Source/shell"
)

func showAliases(sh *shell.Shell, args []string) { //show them
	if len(args) > 0 {
		sh.PrintUsage("alias", "add it in your json, type editconfig.")
		return
	}

	names := []string{}
	for name := range sh.Aliases {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		fmt.Printf("%s = %s\n", color.Paint(color.GREEN, name), sh.Aliases[name])
	}
}
