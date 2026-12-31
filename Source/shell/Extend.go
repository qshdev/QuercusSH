package shell

import (
	"fmt"
	"strings"

	"quercus/Source/color"
	"quercus/Source/parser"
	"quercus/Source/system"
	"quercus/Source/terminal"
)

/*
	EXTEND
*/

func (sh *Shell) Extend(first string) {
	script := ""
	if first != "" && first != `\` {
		script = first + "\n"
	}

	prompt := ""
	if terminal.IsInput() && terminal.IsOutput() {
		prompt = " " + color.Paint(color.WHITE, ">") + " "
	}

	for {
		line, stopped, err := sh.ask(prompt, sh.complete)

		if stopped || err != nil && terminal.IsInput() { //cancel
			if !stopped {
				fmt.Println()
			}
			sh.interrupted = true
			sh.Status = interrupted
			return
		}

		if parser.IsRun(line) {
			break
		}
		script += line + "\n"

		if err != nil {
			break
		}
	}

	if system.IsWindows {
		script = strings.ReplaceAll(script, " \\\n", " ")
	}
	sh.runSystem(script)
}

func pipeToExtend(pipe string) (own string, ok bool) { //send it to extend
	before, ok := strings.CutSuffix(strings.TrimSpace(pipe), "extend")
	if !ok || !strings.HasSuffix(strings.TrimSpace(before), "|") {
		return pipe, false
	}
	return before + ownCommand("extend"), true
}
