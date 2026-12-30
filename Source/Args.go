package main

import (
	"errors"
	"strings"

	"github.com/spf13/pflag"
)

/*
	ARGS: qsh -l -c "command"
*/

type options struct {
	login       bool //start shell, by chsh
	interactive bool
	command     bool //-c, the first of rest
	own         bool //--own, the same but only qsh uses it
	version     bool
	help        bool

	rest  []string //a script or command & its arguments
	usage string
}

func readArgs(args []string) (opt options, err error) {
	flags := pflag.NewFlagSet("qsh", pflag.ContinueOnError)
	flags.SetInterspersed(false) //qsh file.sh -x: -x is for the script
	flags.SortFlags = false
	flags.Usage = func() {} //main does it

	flags.BoolVarP(&opt.command, "command", "c", false, "run a command and exit")
	flags.BoolVarP(&opt.login, "login", "l", false, "start shell, it reads your profile")
	flags.BoolVarP(&opt.interactive, "interactive", "i", false, "ask for commands, even without a terminal")
	flags.BoolVarP(&opt.version, "version", "v", false, "show the version")
	flags.BoolVarP(&opt.help, "help", "h", false, "show this help")
	flags.BoolVar(&opt.own, "own", false, "")
	_ = flags.MarkHidden("own")

	opt.usage = "Usage: qsh [OPTION]... [SCRIPT [ARGUMENT]...]\n\nOptions:\n" + flags.FlagUsages()

	if len(args) == 0 {
		return opt, nil
	}
	if err := flags.Parse(args[1:]); err != nil {
		return opt, err
	}

	opt.rest = flags.Args()
	if strings.HasPrefix(args[0], "-") { //login calls us -qsh
		opt.login = true
	}
	if (opt.command || opt.own) && len(opt.rest) == 0 {
		return opt, errors.New("-c needs a command")
	}
	return opt, nil
}
