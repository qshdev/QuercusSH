package shell

import (
	"os"
	"strings"

	"quercus/Source/parser"
	"quercus/Source/system"
)

/*
	PIPE
*/

func (sh *Shell) runWithPipe(step *parser.Step, c *Command) {
	if c == nil {
		c = &Command{}
	}
	command := step.Command
	after, script := pipeToExtend(step.After)

	switch {
	case c.Name == "rm":
		if !parser.HasFlag(step.Flags(), "-y") && !sh.Confirm() {
			sh.Status = 1
			return
		}
		command = ownCommand(step.Rename("rm -y"))

	case c.Name == "echo" && script:
		command = ownCommand(step.Rename("echo -o"))

	case c.Name != "" && !inSystem(step.Name()):
		command = ownCommand(command)
	}

	if step.Command == "" {
		sh.runSystem(step.Text)
		return
	}
	sh.runSystem(step.Before + command + after)
}

func ownCommand(command string) string {
	exe, err := os.Executable()
	if err != nil {
		exe = "qsh"
	}

	call := ""
	if system.IsWindows {
		call = "& "
	}
	return call + quote(exe) + " --own " + quote(command) + " "
}

func quote(text string) string {
	inside := `'\''`
	if system.IsWindows {
		inside = "''"
	}
	return "'" + strings.ReplaceAll(text, "'", inside) + "'"
}

func inSystem(name string) bool {
	switch name {
	case "cd", "echo", "exit", "export", "pwd", "unset":
		return true
	}

	return system.IsInstalled(name)
}
