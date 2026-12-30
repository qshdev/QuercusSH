package shell

import (
	"fmt"
	"strings"

	"quercus/Source/color"
	"quercus/Source/parser"
	"quercus/Source/terminal"
)

/*
	EXTEND: write many lines, type run & sh runs them
*/

func (sh *Shell) Extend(script *parser.Script) {
	defer script.Close()

	prompt := ""
	if terminal.IsInput() && terminal.IsOutput() {
		prompt = " " + color.Paint(color.WHITE, ">") + " "
	}

	for {
		line, stopped, err := sh.ask(prompt)

		if stopped || err != nil && terminal.IsInput() { //^C, ^D: forget it
			if !stopped {
				fmt.Println()
			}
			sh.interrupted = true
			sh.Status = interrupted
			return
		}

		if script.Add(line) || err != nil { //a pipe can end without run
			break
		}
	}

	sh.runSystem(script.Text())
}

func pipeToExtend(pipe string) (own string, ok bool) { //| extend -> | qsh --own 'extend'
	before, ok := strings.CutSuffix(strings.TrimSpace(pipe), "extend")
	if !ok || !strings.HasSuffix(strings.TrimSpace(before), "|") {
		return pipe, false
	}
	return before + ownCommand("extend"), true
}
