package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"quercus/Source/color"
	"quercus/Source/commands"
	"quercus/Source/shell"
	"quercus/Source/system"
	"quercus/Source/terminal"
)

//go:embed version.txt
var versionFile string

var version = strings.TrimSpace(versionFile)

func main() {
	system.AnswerProfile()
	opt, err := readArgs(os.Args)

	switch {
	case err != nil:
		fmt.Fprintf(os.Stderr, "qsh: %v\n%s", err, opt.usage)
		os.Exit(2)
	case opt.version:
		fmt.Println("qsh v" + version)
	case opt.help:
		fmt.Print(opt.usage)
	default:
		os.Exit(start(opt))
	}
}

func start(opt options) (status int) {
	if opt.login {
		defer openSh(&status)
		if err := system.LoadProfile(); err != nil {
			fmt.Fprintf(os.Stderr, "qsh: your profile was not loaded: %v\n", err)
		}
	}

	system.PrepareTerminal()
	if !terminal.IsOutput() {
		color.Disable()
	}

	switch {
	case opt.own:
		sh := newShell()
		sh.HandleSignals()
		sh.RunText(opt.rest[0])
		return sh.Status

	case opt.command:
		return newShell().RunScript(opt.rest[0], opt.rest[1:])

	case len(opt.rest) > 0:
		return system.BecomeSh(opt.rest...)

	case !terminal.IsInput() && !opt.interactive && !system.IsWindows:
		return system.BecomeSh()
	}

	if opt.login || system.IsSessionLeader() { //do not stop
		system.IgnoreStop()
	}

	sh := newShell()
	sh.HandleSignals()
	if !opt.login && terminal.IsInput() && terminal.IsOutput() && !sh.Install() {
		return 1
	}
	sh.Run()
	return sh.Status
}

func newShell() *shell.Shell {
	return shell.New(version, commands.All())
}

func openSh(status *int) { //if qsh breaks
	if bug := recover(); bug != nil {
		fmt.Fprintf(os.Stderr, "qsh broke: %v\nOpening sh. . .\n", bug)
		*status = system.BecomeSh()
	}
}
