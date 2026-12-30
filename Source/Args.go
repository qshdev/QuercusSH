package main

import (
	"errors"
	"strings"
)

/*
	ARGS: qsh -l -c "command"
*/

type options struct {
	login       bool //start shell, by chsh
	interactive bool
	version     bool
	help        bool

	command *string  //-c, nil = no command
	own     *string  //--own, only qsh uses it
	rest    []string //a script & its arguments
}

func readArgs(args []string) (opt options, err error) {
	if len(args) == 0 {
		return opt, nil
	}

	opt.login = strings.HasPrefix(args[0], "-") //login calls us -qsh
	args = args[1:]

	for len(args) > 0 && len(args[0]) > 1 && args[0][0] == '-' {
		flag := args[0]
		args = args[1:]

		switch flag {
		case "--":
			opt.rest = args
			return opt, nil
		case "--version", "-v":
			opt.version = true
		case "--help", "-h":
			opt.help = true
		case "--login":
			opt.login = true
		case "--own":
			if len(args) == 0 {
				return opt, errors.New("--own needs a command")
			}
			opt.own = &args[0]
			return opt, nil

		default:
			hasCommand, err := opt.letters(flag)
			if err != nil {
				return opt, err
			}
			if hasCommand {
				if len(args) == 0 {
					return opt, errors.New("-c needs a command")
				}
				opt.command, opt.rest = &args[0], args[1:]
				return opt, nil
			}
		}
	}

	opt.rest = args
	return opt, nil
}

func (opt *options) letters(flag string) (hasCommand bool, err error) { //-lic
	for _, letter := range flag[1:] {
		switch letter {
		case 'l':
			opt.login = true
		case 'i':
			opt.interactive = true
		case 'c':
			hasCommand = true
		default:
			return false, errors.New("unknown flag " + flag)
		}
	}
	return hasCommand, nil
}
