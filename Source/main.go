package main

import (
	"fmt"
	"os"

	"quercus/Source/color"
	"quercus/Source/commands"
	"quercus/Source/shell"
	"quercus/Source/system"
	"quercus/Source/terminal"
)

const version = "0.4.0"

const usage = `Usage: qsh [OPTION]... [SCRIPT [ARGUMENT]...]

Options:
  -c COMMAND     run a command and exit
  -l, --login    start shell, it reads your profile
  -i             ask for commands, even without a terminal
  -v, --version  show the version
  -h, --help     show this help
`

func main() {
	system.AnswerProfile()
	opt, err := readArgs(os.Args)

	switch {
	case err != nil:
		fmt.Fprintf(os.Stderr, "qsh: %v\n%s", err, usage)
		os.Exit(2)
	case opt.version:
		fmt.Println("qsh v" + version)
	case opt.help:
		fmt.Print(usage)
	default:
		os.Exit(start(opt))
	}
}

func start(opt options) (status int) {
	if opt.login {
		defer openSh(&status)
		system.LoadProfile()
	}

	system.PrepareTerminal()
	if !terminal.IsOutput() {
		color.Disable()
	}

	switch {
	case opt.own != nil:
		sh := newShell()
		sh.HandleSignals()
		sh.RunText(*opt.own)
		return sh.Status

	case opt.command != nil:
		return newShell().RunScript(*opt.command, opt.rest)

	case len(opt.rest) > 0: //scripts are for sh
		return system.BecomeSh(opt.rest...)

	case !terminal.IsInput() && !opt.interactive && !system.IsWindows:
		return system.BecomeSh()
	}

	if opt.login || system.IsSessionLeader() { //if we stop, nobody can wake us up
		system.IgnoreStop()
	}

	sh := newShell()
	sh.HandleSignals()
	sh.Run()
	return sh.Status
}

func newShell() *shell.Shell {
	return shell.New(version, commands.All())
}

func openSh(status *int) { //if qsh breaks, you still have a shell
	if bug := recover(); bug != nil {
		fmt.Fprintf(os.Stderr, "qsh broke: %v\nOpening sh. . .\n", bug)
		*status = system.BecomeSh()
	}
}
