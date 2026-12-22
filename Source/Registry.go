package main

import (
	"strings"
)

type Command struct {
	Name    string
	Aliases []string
	Usage   string
	Desc    string
	Run     func([]string)
}

var registry = []Command {
	{Name: "backdir", Aliases: []string{".."}, Desc: "Change directory to the back one.", Run: func([]string) { backdir() }},
	{Name: "cat", Aliases: []string{"showfile", "showall", "show"}, Desc: "Show the content of a file.", Run: cat},
	{Name: "cd", Aliases: []string{"chdir"}, Desc: "Change the current directory.", Run: cd},
	{Name: "clear", Desc: "Clear the screen.", Run: func([]string) { clear() }},
	{Name: "date", Aliases: []string{"dt"}, Desc: "Show the actual date and time.", Run: func([]string) { date() }},
	{Name: "echo", Aliases: []string{"words"}, Usage: "l = lower, u = upper", Desc: "Write & count a line.", Run: echo},
	{Name: "exe", Aliases: []string{"execute", "runbin", "runbinfile", "bin"}, Desc: "Run a binary file.", Run: runbin1},
	{Name: "g++", Aliases: []string{"clang++", "compcpp", "compilecpp"}, Desc: "Compile a C++ file into a binary file.", Run: compilecpp},
	{Name: "gcc", Aliases: []string{"clang", "compc", "compilec"}, Desc: "Compile a C file into a binary file.", Run: compilec},
	{Name: "history", Aliases: []string{"typed", "hist"}, Usage: "t = total, p = path", Desc: "Show typed command status.", Run: history},
	{Name: "hi", Desc: "A greeting with your name!", Run: func([]string) { hi() }},
	{Name: "ls", Aliases: []string{"list"}, Usage: "arguments", Desc: "List the files in the current directory.", Run: list},
	{Name: "mkdir", Aliases: []string{"makedir"}, Usage: "p = create parents", Desc: "Create a new directory.", Run: mkdir},
	{Name: "nano", Desc: "Modify a file with the nano editor.", Run: nano},
	{Name: "nvim", Aliases: []string{"neovim", "vim"}, Desc: "Open a file with neovim.", Run: nvim},
	{Name: "openfile", Aliases: []string{"mod", "edit", "open"}, Usage: "editor flags: --nvim --nano --code --vim --helix --micro --zed ...", Desc: "Open a file with your editor.", Run: openFile},
	{Name: "editconfig", Desc: "Open your json config and set your preferences.", Run: func([]string) { editConfig() }},
	{Name: "openhistory", Desc: "Open the history file with your editor.", Run: func([]string) { openHistory() }},
	{Name: "resethistory", Desc: "Clear history commands.", Run: func([]string) { resetHistory() }},
	{Name: "pwd", Aliases: []string{"whereami"}, Desc: "Get the path of where you are.", Run: func([]string) { pwd() }},
	{Name: "reload", Desc: "Reload and apply the current settings.", Run: func([]string) { loadConfig() }},
	{Name: "rm", Aliases: []string{"remove", "delete", "dl"}, Usage: "y = yes (skip confirm)", Desc: "Remove a file/directory.", Run: remove},
	{Name: "rnum", Usage: "[minimum] [maximum]", Desc: "Bring you a random number.", Run: rnum},
	{Name: "runpy", Aliases: []string{"python3", "python"}, Desc: "Run a python file.", Run: runpy},
	{Name: "showinfo", Desc: "Show the shell info like a neofetch.", Run: func([]string) { showinfo() }},
	{Name: "time", Aliases: []string{"tm"}, Desc: "Show the current time.", Run: func([]string) { timecmd() }},
	{Name: "whoami", Desc: "Show your username.", Run: func([]string) { whoami() }},
	{Name: "exit", Aliases: []string{"quit"}, Desc: "Bye bye!", Run: func([]string) {}},
}

var commandMap map[string]*Command

func init() {
	commandMap = make(map[string]*Command)

	registry = append([]Command{{Name: "help", Desc: "Show this help.", Run: func([]string) { help() }}}, registry...)

	for i := range registry {
		c := &registry[i]
		commandMap[strings.ToLower(c.Name)] = c

		for _, a := range c.Aliases {
			commandMap[strings.ToLower(a)] = c
		}
	}
}
