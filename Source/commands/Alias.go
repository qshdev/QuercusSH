package commands

import (
	"fmt"
	"maps"
	"slices"

	"quercus/Source/color"
	"quercus/Source/shell"
)

func showAliases(sh *shell.Shell, args []string) {
	if len(args) > 0 {
		sh.PrintUsage("alias", "type editconfig to add one")
		return
	}

	for _, name := range slices.Sorted(maps.Keys(sh.Aliases)) {
		fmt.Printf("%s = %s\n", color.Paint(color.GREEN, name), sh.Aliases[name])
	}
}
