package shell

import (
	"strings"
)

/*
	COMMAND: the list is in commands/Registry.go
*/

type Command struct {
	Name    string
	Aliases []string
	Usage   string //what goes after the name
	Flags   Flags  //for --help
	Desc    string
	Special bool //"\n" is a new line
	Run     func(sh *Shell, args []string)
}

func indexCommands(cmds []Command) map[string]*Command { //by name & alias
	index := make(map[string]*Command)

	for i := range cmds {
		c := &cmds[i]
		index[strings.ToLower(c.Name)] = c

		for _, a := range c.Aliases {
			index[strings.ToLower(a)] = c
		}
	}

	return index
}
