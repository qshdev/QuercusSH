package shell

import (
	"strings"
)

/*
	COMMAND
*/

type Command struct {
	Name    string
	Aliases []string
	Usage   string
	Flags   Flags
	Desc    string
	Special bool //understands special letters
	Run     func(sh *Shell, args []string)
}

func indexCommands(cmds []Command) map[string]*Command {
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
