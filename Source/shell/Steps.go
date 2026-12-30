package shell

import (
	"strings"

	"quercus/Source/parser"
	"quercus/Source/system"
)

/*
	STEPS: cd a && ls -> first "cd a", then "ls"
*/

func (sh *Shell) runLine(line string) {
	for !sh.Done && !sh.interrupted && strings.TrimSpace(line) != "" {
		step, op, rest := parser.SplitFirst(line)

		if strings.TrimSpace(step) == "" || parser.IsCompound(step) {
			sh.runSystem(line) //all to sh
			return
		}

		sh.runStep(step)
		line = sh.skipSteps(op, rest)
	}
}

func (sh *Shell) mustSkip(op string) bool {
	return op == "&&" && sh.Status != 0 || op == "||" && sh.Status == 0
}

func (sh *Shell) skipSteps(op, rest string) string { //return what is left to run
	for sh.mustSkip(op) {
		step, nextOp, nextRest := parser.SplitFirst(rest)

		if parser.IsCompound(step) { //sh knows where it ends
			sh.skipInSystem(op, rest)
			return ""
		}

		op, rest = nextOp, nextRest
	}

	return rest
}

func (sh *Shell) skipInSystem(op, rest string) {
	if system.IsWindows { //only in unix
		return
	}

	if op == "&&" {
		sh.runSystem("false && " + rest)
	} else {
		sh.runSystem("true || " + rest)
	}
}

func (sh *Shell) runStep(step string) { //one command
	raw, err := parser.RawWords(step)
	if err != nil {
		sh.PrintUsage("qsh", err.Error()+".")
		return
	}

	name := strings.ToLower(raw[0])
	c, builtin := sh.lookup[name]

	if ours, pipe := parser.SplitPipe(step); pipe != "" {
		sh.runWithPipe(ours, pipe)
		return
	}

	local := strings.HasPrefix(name, "./") || strings.HasPrefix(name, ".\\")

	if !builtin && !local && !parser.OnlyAssignments(raw) {
		sh.runSystem(step)
		return
	}

	args, err := parser.Words(step, sh.valueOf, builtin && c.Special)
	if err != nil {
		sh.PrintUsage("qsh", err.Error()+".")
		return
	}

	if sh.interrupted { //^C in $(command)
		return
	}

	sh.Status = 0

	switch {
	case builtin && len(args) > 1 && args[1] == "--help":
		c.printHelp()
	case builtin:
		c.Run(sh, args[1:])
	case local:
		sh.RunProgram(args[0], args[1:]...)
	default:
		sh.lookup["export"].Run(sh, args) //NAME=value
	}
}
