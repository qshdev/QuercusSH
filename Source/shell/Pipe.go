package shell

import (
	"os"
	"strings"

	"quercus/Source/parser"
	"quercus/Source/system"
)

/*
	PIPE: history | wc -> qsh --own 'history ' | wc
*/

func (sh *Shell) runWithPipe(command, pipe string) {
	words, err := parser.RawWords(command)

	if err == nil && len(words) > 0 {
		c, builtin := sh.lookup[strings.ToLower(words[0])]

		switch {
		case builtin && c.Name == "rm": //the system one doesn't protect anything
			if flags, _ := parser.SplitFlags(words); !parser.HasFlag(flags, "-y") && !sh.Confirm() {
				sh.Status = 1
				return
			}
			command = ownCommand(strings.Replace(command, words[0], "rm -y", 1)) //we asked here
		case builtin && !inSystem(words[0]):
			command = ownCommand(command)
		}
	}

	sh.runSystem(command + pipe)
}

func ownCommand(command string) string { //the same line, but qsh runs it
	exe, err := os.Executable()
	if err != nil {
		exe = "qsh"
	}

	if system.IsWindows { //powershell has other quotes
		return "& " + windowsQuote(exe) + " --own " + windowsQuote(command) + " "
	}
	return quote(exe) + " --own " + quote(command) + " "
}

func quote(text string) string { //it's -> 'it'\''s'
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

func windowsQuote(text string) string { //it's -> 'it''s'
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}

func inSystem(name string) bool { //does sh have it too?
	switch name {
	case "cd", "echo", "exit", "export", "pwd", "unset":
		return true
	}

	return system.IsInstalled(name)
}
