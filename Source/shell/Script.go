package shell

import (
	"strings"

	"quercus/Source/parser"
	"quercus/Source/system"
)

/*
	SCRIPT: qsh -c "command", sh runs it if nothing is ours
*/

func (sh *Shell) RunScript(text string, args []string) (status int) {
	if !sh.hasOwn(text) {
		return system.BecomeSh(append([]string{"-c", text}, args...)...)
	}

	sh.HandleSignals()
	sh.RunText(text)
	return sh.Status
}

func (sh *Shell) hasOwn(text string) bool { //history, help, your aliases ...
	line := parser.StripComment(text)

	for line != "" {
		step, _, rest := parser.SplitFirst(line)
		if parser.IsCompound(step) {
			return false
		}

		command, _ := parser.SplitPipe(step)
		words, err := parser.RawWords(command)
		if err == nil && len(words) > 0 && sh.isOwn(words) {
			return true
		}
		line = rest
	}
	return false
}

func (sh *Shell) isOwn(words []string) bool {
	name := words[0]
	if inSystem(name) || name == "time" && len(words) > 1 { //time ls is from sh
		return false
	}

	_, alias := sh.Aliases[name]
	_, builtin := sh.lookup[strings.ToLower(name)]
	return alias || builtin
}
