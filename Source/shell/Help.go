package shell

import (
	"fmt"
	"strings"

	"quercus/Source/color"
)

/*
	HELP
*/

type Flags [][2]string

func (sh *Shell) PrintHelp() {
	width := 0
	for _, c := range sh.Commands {
		width = max(width, len(c.syntax()))
	}

	fmt.Printf("Usage: %s\n\nCommands:\n", paintSyntax("command [option] [argument]"))
	for _, c := range sh.Commands {
		printRow(paintSyntax(c.syntax()), c.Desc, width-len(c.syntax()))
	}
	fmt.Printf("\nType %s to see more about one.\n", paintSyntax("command --help"))
}

func (c *Command) printHelp() {
	flags := append(Flags{}, c.Flags...)
	flags = append(flags, [2]string{"--help", "show this help"})

	width := 0
	for _, f := range flags {
		width = max(width, len(f[0]))
	}

	fmt.Printf("Usage: %s\n%s\n\nOptions:\n", paintSyntax(c.syntax()), c.Desc)
	for _, f := range flags {
		printRow(color.Paint(color.GREEN, f[0]), f[1], width-len(f[0]))
	}

	if len(c.Aliases) > 0 {
		fmt.Printf("\nOther names: %s\n", strings.Join(c.Aliases, ", "))
	}
}

func (c *Command) syntax() string { //name & usage
	return strings.TrimSpace(c.Name + " " + c.Usage)
}

func printRow(left, right string, space int) {
	fmt.Printf("  %s%s  %s\n", left, strings.Repeat(" ", space), right)
}

func paintSyntax(text string) string {
	name, rest, _ := strings.Cut(text, " ")
	rest = strings.NewReplacer("[", color.Paint(color.BLUE, "["), "]", color.Paint(color.BLUE, "]")).Replace(rest)
	return strings.TrimSpace(color.Paint(color.GREEN, name) + " " + rest)
}
