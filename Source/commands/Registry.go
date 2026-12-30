package commands

import (
	"quercus/Source/shell"
)

/*
	COMMANDS: add yours here
*/

func All() []shell.Command {
	return []shell.Command{
		{Name: "help", Desc: "Show this help.", Run: help},
		{Name: "alias", Desc: "Show your aliases.", Run: showAliases},
		{Name: "backdir", Aliases: []string{".."}, Desc: "Change directory to the back one.", Run: backdir},
		{Name: "cat", Aliases: []string{"showfile", "showall", "show"}, Usage: "[-n] FILE...", Desc: "Show the content of a file.", Flags: shell.Flags{{"-n", "number the lines"}, {"-A ...", "flags of the system cat"}}, Run: cat},
		{Name: "cd", Aliases: []string{"chdir"}, Usage: "[FOLDER]", Desc: "Change the current directory.", Flags: shell.Flags{{"-", "go to the last folder"}}, Run: cd},
		{Name: "clear", Desc: "Clear the screen.", Run: clearScreen},
		{Name: "date", Aliases: []string{"dt"}, Usage: "[+FORMAT]", Desc: "Show the actual date and time.", Flags: shell.Flags{{"+FORMAT", "like +%Y, uses the system date"}}, Run: date},
		{Name: "echo", Aliases: []string{"words"}, Usage: "[-luon] [TEXT]...", Desc: "Write & count a line.", Flags: shell.Flags{{"-l", "lower case"}, {"-u", "upper case"}, {"-o", "only text, no count"}, {"-n", "no new line, no count"}}, Special: true, Run: echo},
		{Name: "exe", Aliases: []string{"execute", "runbin", "runbinfile", "bin"}, Usage: "FILE [ARGUMENT]...", Desc: "Run a binary file.", Run: runbin},
		{Name: "g++", Aliases: []string{"clang++", "compcpp", "compilecpp"}, Usage: "FILE...", Desc: "Compile a C++ file into a binary file.", Run: compilecpp},
		{Name: "gcc", Aliases: []string{"clang", "compc", "compilec"}, Usage: "FILE...", Desc: "Compile a C file into a binary file.", Run: compilec},
		{Name: "history", Aliases: []string{"typed", "hist"}, Usage: "[-tp]", Desc: "Show typed command status.", Flags: shell.Flags{{"-t", "only the total"}, {"-p", "show the path"}}, Run: showHistory},
		{Name: "hi", Desc: "A greeting with your name!", Run: hi},
		{Name: "ls", Aliases: []string{"list"}, Usage: "[-la] [FILE]...", Desc: "List the files in the current directory.", Flags: shell.Flags{{"-l, -a ...", "flags of the system ls"}}, Run: list},
		{Name: "mkdir", Aliases: []string{"makedir"}, Usage: "[-p] FOLDER...", Desc: "Create a new directory.", Flags: shell.Flags{{"-p", "create parents"}}, Run: mkdir},
		{Name: "nano", Usage: "[FILE]...", Desc: "Modify a file with the nano editor.", Run: nano},
		{Name: "nvim", Aliases: []string{"neovim", "vim"}, Usage: "[FILE]...", Desc: "Open a file with neovim.", Run: nvim},
		{Name: "openfile", Aliases: []string{"mod", "edit", "open"}, Usage: "[--EDITOR] FILE...", Desc: "Open a file with your editor.", Flags: shell.Flags{{"--EDITOR", "--nvim --nano --code --vim --helix --micro --zed ..."}}, Run: openFile},
		{Name: "editconfig", Desc: "Open your json config and set your preferences.", Run: editConfig},
		{Name: "openhistory", Desc: "Open the history file with your editor.", Run: openHistory},
		{Name: "resethistory", Desc: "Clear history commands.", Run: resetHistory},
		{Name: "pwd", Aliases: []string{"whereami"}, Desc: "Get the path of where you are.", Run: pwd},
		{Name: "reload", Desc: "Reload and apply the current settings.", Run: reload},
		{Name: "rm", Aliases: []string{"remove", "delete", "dl"}, Usage: "[-yrf] FILE...", Desc: "Remove files/directories.", Flags: shell.Flags{{"-y", "yes, skip confirm"}, {"-f", "ignore missing files"}, {"-r, -R", "not needed, folders are removed too"}}, Run: remove},
		{Name: "rnum", Usage: "[MINIMUM] [MAXIMUM]", Desc: "Bring you a random number.", Run: rnum},
		{Name: "runpy", Aliases: []string{"python3", "python"}, Usage: "[FILE] [ARGUMENT]...", Desc: "Run a python file.", Run: runpy},
		{Name: "showinfo", Desc: "Show the shell info like a neofetch.", Run: showinfo},
		{Name: "time", Aliases: []string{"tm"}, Desc: "Show the current time.", Run: timecmd},
		{Name: "whoami", Desc: "Show your username.", Run: whoami},
		{Name: "export", Usage: "[NAME=value]...", Desc: "Create a variable, use it with $NAME.", Run: export},
		{Name: "unset", Usage: "NAME...", Desc: "Remove a variable.", Run: unset},
		{Name: "exit", Aliases: []string{"quit", "logout"}, Usage: "[STATUS]", Desc: "Bye bye!", Run: exit},
	}
}
