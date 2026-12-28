package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
)

const noUser = "NOUSER" //when the enviroment has no user

/*
	SHELL: all the data of a session
*/

type Shell struct {
	User     string
	Hostname string

	userColor  string //-|
	pathColor  string // }-- edit in quercus.json
	inputColor string //-|

	configPath  string
	historyPath string

	in       *bufio.Reader //reader, if no terminal
	editor   *lineEditor   //nil if no terminal
	recent   recentLines   //for up & down
	aliases  map[string]string
	commands []Command //for help
	lookup   map[string]*Command
	done     bool //true after exit

	status      int  //0 = ok
	interrupted bool //by ^C

	interactive  atomic.Bool  //--|
	childRunning atomic.Bool  //  }-- for signals
	childEnded   atomic.Int64 //--|
}

func NewShell() *Shell {
	sh := &Shell{
		User:       envUser(),
		Hostname:   "Unknown",
		userColor:  GREEN,
		pathColor:  BLUE,
		inputColor: WHITE,
		in:         bufio.NewReader(os.Stdin),
		commands:   builtins(),
	}

	if host, err := os.Hostname(); err == nil {
		sh.Hostname = host
	}

	sh.lookup = indexCommands(sh.commands)
	sh.configPath, sh.historyPath = defaultPaths()
	sh.ensureFiles()
	sh.loadConfig()
	sh.recent, _ = sh.readHistory()

	return sh
}

func (sh *Shell) Run() { //Main bucle
	sh.editor = newLineEditor(sh)
	sh.interactive.Store(sh.editor != nil)

	for !sh.done {
		sh.execute(sh.readLine())
	}

	sh.goodbye("")
}

func (sh *Shell) readLine() string {
	line, _, err := sh.ask(sh.prompt())

	if err != nil {
		if errors.Is(err, io.EOF) {
			fmt.Println()
			return "exit"
		}
		fmt.Printf("%sError%s: Something went wrong.\n Exiting . . .\n", RED, RESET)
		return "exit"
	}

	return line
}

func (sh *Shell) ask(prompt string) (line string, interrupted bool, err error) {
	if sh.editor != nil {
		line, interrupted, err = sh.editor.read(prompt)
	} else {
		fmt.Print(prompt)
		line, err = sh.in.ReadString('\n')
	}

	return strings.TrimSpace(line), interrupted, err
}

func (sh *Shell) confirm() bool { //^C, ^D = no
	for {
		answer, interrupted, err := sh.ask("Are you sure? y|n: ")

		switch strings.ToLower(answer) {
		case "y", "yes":
			return true
		case "n", "no":
			fmt.Println("Abort.")
			return false
		}

		if interrupted || err != nil {
			fmt.Println("\nAbort.")
			return false
		}

		fmt.Printf("%sInvalid option%s, try again.\n", YELLOW, RESET)
	}
}

func (sh *Shell) execute(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}

	sh.recordHistory(line)
	sh.recent = append(sh.recent, line)
	sh.interrupted = false
	sh.runText(line)
}

func (sh *Shell) runText(line string) { //ready to run
	sh.runLine(sh.addAliases(stripComment(line)))
}

/*
	STEPS: cd a && ls -> first "cd a", then "ls"
*/

func (sh *Shell) runLine(line string) {
	for !sh.done && !sh.interrupted && strings.TrimSpace(line) != "" {
		step, op, rest := splitFirst(line)

		if strings.TrimSpace(step) == "" || isCompound(step) {
			sh.runSystem(line) //all to sh
			return
		}

		sh.runStep(step)
		line = sh.skipSteps(op, rest)
	}
}

func (sh *Shell) mustSkip(op string) bool {
	return op == "&&" && sh.status != 0 || op == "||" && sh.status == 0
}

func (sh *Shell) skipSteps(op, rest string) string { //return what is left to run
	for sh.mustSkip(op) {
		step, nextOp, nextRest := splitFirst(rest)

		if isCompound(step) { //sh knows where it ends
			sh.skipInSystem(op, rest)
			return ""
		}

		op, rest = nextOp, nextRest
	}

	return rest
}

func (sh *Shell) skipInSystem(op, rest string) {
	if !escapes { //not in windows
		return
	}

	if op == "&&" {
		sh.runSystem("false && " + rest)
	} else {
		sh.runSystem("true || " + rest)
	}
}

func (sh *Shell) runStep(step string) { //one command
	raw, err := rawWords(step)
	if err != nil {
		sh.printUsage("qsh", err.Error()+".")
		return
	}

	name := strings.ToLower(raw[0])
	c, builtin := sh.lookup[name]
	local := strings.HasPrefix(name, "./") || strings.HasPrefix(name, ".\\")
	ours := builtin || local || onlyAssignments(raw)

	if !ours || hasPipes(step) {
		if builtin && c.Name == "rm" && !sh.confirm() { //system rm never asks
			sh.status = 1
			return
		}
		sh.runSystem(step)
		return
	}

	args, err := sh.words(step)
	if err != nil {
		sh.printUsage("qsh", err.Error()+".")
		return
	}

	if sh.interrupted { //^C in $(command)
		return
	}

	sh.status = 0

	switch {
	case builtin:
		c.Run(sh, args[1:])
	case local:
		sh.runProgram(args[0], args[1:]...)
	default:
		export(sh, args) //NAME=value
	}
}
