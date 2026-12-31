package shell

import (
	"strings"

	"quercus/Source/parser"
	"quercus/Source/system"
)

/*
	SCRIPT
*/

func (sh *Shell) RunScript(text string, args []string) (status int) {
	if !sh.hasOwn(text) {
		return system.BecomeSh(append([]string{"-c", text}, args...)...)
	}

	sh.HandleSignals()
	sh.RunText(text)
	return sh.Status
}

func (sh *Shell) hasOwn(text string) bool {
	steps, err := parser.Split(text)
	if err != nil {
		return false
	}

	for _, step := range steps {
		if step.ForSh {
			return false
		}
		if sh.isOwn(&step) {
			return true
		}
	}
	return false
}

func (sh *Shell) isOwn(step *parser.Step) bool {
	name := step.Name()
	if inSystem(name) || name == "time" && step.HasArgs() { //the system one
		return false
	}

	_, alias := sh.Aliases[name]
	_, builtin := sh.lookup[strings.ToLower(name)]
	return alias || builtin
}
