package shell

import (
	"strings"

	"quercus/Source/parser"
)

/*
	STEPS: cd a && ls -> first "cd a", then "ls"
*/

func (sh *Shell) RunText(line string) {
	line = sh.replaceAliases(line)

	steps, err := parser.Split(line)
	if err != nil { //sh says what is wrong
		sh.runSystem(line)
		return
	}

	for _, step := range steps {
		if sh.Done || sh.interrupted {
			return
		}
		if sh.mustSkip(step.Op) {
			continue
		}
		if step.ForSh {
			sh.runSystem(step.Rest)
			return
		}
		sh.runStep(&step)
	}
}

func (sh *Shell) mustSkip(op string) bool {
	return op == "&&" && sh.Status != 0 || op == "||" && sh.Status == 0
}

func (sh *Shell) runStep(step *parser.Step) { //one command
	name := strings.ToLower(step.Name())
	c := sh.lookup[name] //nil = isn't ours
	local := strings.HasPrefix(name, "./") || strings.HasPrefix(name, `.\`)

	switch {
	case !step.IsAlone():
		sh.runWithPipe(step, c)
	case c != nil || local || step.IsAssignment():
		sh.runOwn(step, c)
	default:
		sh.runSystem(step.Text)
	}
}

func (sh *Shell) runOwn(step *parser.Step, c *Command) {
	args, err := step.Words(parser.Values{
		Variable: sh.valueOf,
		Output:   sh.capture,
		Special:  c != nil && c.Special,
	})
	if err != nil {
		sh.PrintUsage("qsh", err.Error()+".")
		return
	}

	if sh.interrupted { //^C in $(command)
		return
	}

	sh.Status = 0

	switch {
	case step.IsAssignment(): //NAME=value
		sh.lookup["export"].Run(sh, args)
	case c == nil: // ./program
		sh.RunProgram(args[0], args[1:]...)
	case len(args) > 1 && args[1] == "--help":
		c.printHelp()
	default:
		c.Run(sh, args[1:])
	}
}
