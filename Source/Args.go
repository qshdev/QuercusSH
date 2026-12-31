package main

import (
	"errors"
	"strings"

	"github.com/spf13/pflag"
)

/*
	ARGS
*/

type options struct {
	login       bool //chsh
	interactive bool
	command     bool
	own         bool //only for qsh
	version     bool
	help        bool

	rest  []string
	usage string
}

func readArgs(args []string) (opt options, err error) {
	flags := pflag.NewFlagSet("qsh", pflag.ContinueOnError)
	flags.SetInterspersed(false) //the rest is for the script
	flags.SortFlags = false
	flags.Usage = func() {}

	flags.BoolVarP(&opt.command, "command", "c", false, "run a command & exit")
	flags.BoolVarP(&opt.login, "login", "l", false, "start shell with your profile")
	flags.BoolVarP(&opt.interactive, "interactive", "i", false, "always ask for commands")
	flags.BoolVarP(&opt.version, "version", "v", false, "show the version")
	flags.BoolVarP(&opt.help, "help", "h", false, "show this help")
	flags.BoolVar(&opt.own, "own", false, "")
	_ = flags.MarkHidden("own")

	opt.usage = "Usage: qsh [option] [script] [argument]\n\nOptions:\n" + flags.FlagUsages()

	if len(args) == 0 {
		return opt, nil
	}
	if err := flags.Parse(args[1:]); err != nil {
		return opt, err
	}

	opt.rest = flags.Args()
	if strings.HasPrefix(args[0], "-") { //login puts a dash
		opt.login = true
	}
	if (opt.command || opt.own) && len(opt.rest) == 0 {
		return opt, errors.New("-c needs a command")
	}
	return opt, nil
}
