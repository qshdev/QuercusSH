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

func (sh *Shell) runWithPipe(step *parser.Step, c *Command) {
	if c == nil {
		c = &Command{} //isn't ours
	}
	command := step.Command
	after, script := pipeToExtend(step.After)

	switch {
	case c.Name == "rm": //the system one doesn't protect anything
		if !parser.HasFlag(step.Flags(), "-y") && !sh.Confirm() {
			sh.Status = 1
			return
		}
		command = ownCommand(step.Rename("rm -y")) //we asked here

	case c.Name == "echo" && script: //every sh reads \n in its own way
		command = ownCommand(step.Rename("echo -o"))

	case c.Name != "" && !inSystem(step.Name()):
		command = ownCommand(command)
	}

	if step.Command == "" { //( ... ), or only > file
		sh.runSystem(step.Text)
		return
	}
	sh.runSystem(step.Before + command + after)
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
