package main

import (
	"strings"
)

type Command struct {
	Name    string
	Aliases []string
	Usage   string
	Desc    string
	Run     func(sh *Shell, args []string)
}

/*
	COMMANDS: add yours here
*/

func builtins() []Command {
	return []Command{
		{Name: "help", Desc: "Show this help.", Run: help},
		{Name: "alias", Desc: "Show your aliases.", Run: alias},
		{Name: "backdir", Aliases: []string{".."}, Desc: "Change directory to the back one.", Run: backdir},
		{Name: "cat", Aliases: []string{"showfile", "showall", "show"}, Desc: "Show the content of a file.", Run: cat},
		{Name: "cd", Aliases: []string{"chdir"}, Usage: "folder, - = the last one", Desc: "Change the current directory.", Run: cd},
		{Name: "clear", Desc: "Clear the screen.", Run: clearScreen},
		{Name: "date", Aliases: []string{"dt"}, Desc: "Show the actual date and time.", Run: date},
		{Name: "echo", Aliases: []string{"words"}, Usage: "l = lower, u = upper, o = only text, n = no new line", Desc: "Write & count a line.", Run: echo},
		{Name: "exe", Aliases: []string{"execute", "runbin", "runbinfile", "bin"}, Desc: "Run a binary file.", Run: runbin},
		{Name: "g++", Aliases: []string{"clang++", "compcpp", "compilecpp"}, Desc: "Compile a C++ file into a binary file.", Run: compilecpp},
		{Name: "gcc", Aliases: []string{"clang", "compc", "compilec"}, Desc: "Compile a C file into a binary file.", Run: compilec},
		{Name: "history", Aliases: []string{"typed", "hist"}, Usage: "t = total, p = path", Desc: "Show typed command status.", Run: history},
		{Name: "hi", Desc: "A greeting with your name!", Run: hi},
		{Name: "ls", Aliases: []string{"list"}, Usage: "arguments", Desc: "List the files in the current directory.", Run: list},
		{Name: "mkdir", Aliases: []string{"makedir"}, Usage: "p = create parents", Desc: "Create a new directory.", Run: mkdir},
		{Name: "nano", Desc: "Modify a file with the nano editor.", Run: nano},
		{Name: "nvim", Aliases: []string{"neovim", "vim"}, Desc: "Open a file with neovim.", Run: nvim},
		{Name: "openfile", Aliases: []string{"mod", "edit", "open"}, Usage: "editor flags: --nvim --nano --code --vim --helix --micro --zed ...", Desc: "Open a file with your editor.", Run: openFile},
		{Name: "editconfig", Desc: "Open your json config and set your preferences.", Run: editConfig},
		{Name: "openhistory", Desc: "Open the history file with your editor.", Run: openHistory},
		{Name: "resethistory", Desc: "Clear history commands.", Run: resetHistory},
		{Name: "pwd", Aliases: []string{"whereami"}, Desc: "Get the path of where you are.", Run: pwd},
		{Name: "reload", Desc: "Reload and apply the current settings.", Run: reload},
		{Name: "rm", Aliases: []string{"remove", "delete", "dl"}, Usage: "y = yes (skip confirm)", Desc: "Remove files/directories.", Run: remove},
		{Name: "rnum", Usage: "[minimum] [maximum]", Desc: "Bring you a random number.", Run: rnum},
		{Name: "runpy", Aliases: []string{"python3", "python"}, Desc: "Run a python file.", Run: runpy},
		{Name: "showinfo", Desc: "Show the shell info like a neofetch.", Run: showinfo},
		{Name: "time", Aliases: []string{"tm"}, Desc: "Show the current time.", Run: timecmd},
		{Name: "whoami", Desc: "Show your username.", Run: whoami},
		{Name: "export", Usage: "NAME=value", Desc: "Create a variable, use it with $NAME.", Run: export},
		{Name: "unset", Usage: "NAME", Desc: "Remove a variable.", Run: unset},
		{Name: "exit", Aliases: []string{"quit"}, Desc: "Bye bye!", Run: exit},
	}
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
