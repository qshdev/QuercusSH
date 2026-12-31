package shell

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"

	"quercus/Source/color"
	"quercus/Source/config"
	"quercus/Source/parser"
	"quercus/Source/system"
	"quercus/Source/terminal"
)

const NoUser = "NOUSER"

/*
	SHELL
*/

type Shell struct {
	Version  string
	User     string
	Hostname string

	userColor  string
	pathColor  string //colors from your json
	inputColor string

	ConfigPath  string
	HistoryPath string

	in       *bufio.Reader
	editor   *terminal.Editor
	Recent   terminal.History
	Aliases  map[string]string
	Commands []Command
	lookup   map[string]*Command
	Done     bool

	Status      int //zero is fine
	interrupted bool

	interactive  atomic.Bool
	childRunning atomic.Bool
	childEnded   atomic.Int64

	latest chan string //new version
}

func New(version string, commands []Command) *Shell {
	sh := &Shell{
		Version:    version,
		User:       system.UserName(),
		Hostname:   "Unknown",
		userColor:  color.GREEN,
		pathColor:  color.BLUE,
		inputColor: color.RESET,
		in:         bufio.NewReader(os.Stdin),
		Commands:   commands,
		latest:     make(chan string, 1),
	}

	if sh.User == "" {
		sh.User = NoUser
	}
	if host, err := os.Hostname(); err == nil {
		sh.Hostname = host
	}

	sh.lookup = indexCommands(sh.Commands)
	sh.ConfigPath, sh.HistoryPath = config.Paths()
	sh.createFiles()
	sh.LoadConfig()

	return sh
}

func (sh *Shell) Run() { //main bucle
	sh.Recent, _ = config.ReadHistory(sh.HistoryPath)
	sh.editor = terminal.NewEditor(&sh.Recent)
	sh.interactive.Store(sh.editor != nil)

	sh.findUpdate()
	for !sh.Done {
		sh.offerUpdate()
		sh.execute(sh.readLine())
	}

	sh.goodbye("")
}

func (sh *Shell) readLine() string {
	line, _, err := sh.ask(sh.prompt(), sh.complete)
	if err == nil {
		return line
	}

	if errors.Is(err, io.EOF) {
		fmt.Println()
	} else {
		fmt.Printf("%s: Something went wrong.\n Exiting . . .\n", color.Paint(color.RED, "Error"))
	}
	return "exit"
}

func (sh *Shell) ask(prompt string, complete terminal.Complete) (line string, interrupted bool, err error) {
	if sh.editor != nil {
		line, interrupted, err = sh.editor.Read(prompt, complete)
	} else {
		fmt.Print(prompt)
		line, err = sh.in.ReadString('\n')
	}

	return strings.TrimRight(line, "\r\n"), interrupted, err
}

func (sh *Shell) Confirm() bool {
	return sh.Ask("Are you sure? y|n: ", "Abort.")
}

func (sh *Shell) Ask(question, no string) bool {
	for {
		answer, interrupted, err := sh.ask(question, nil)

		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "y", "yes":
			return true
		case "n", "no":
			fmt.Println(no)
			return false
		}

		if interrupted || err != nil {
			fmt.Println("\n" + no)
			return false
		}

		fmt.Printf("%s, try again.\n", color.Paint(color.YELLOW, "Invalid option"))
	}
}

func (sh *Shell) execute(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}

	sh.interrupted = false

	if parser.EndsOpen(line) { //ends with a slash
		sh.Extend(line)
		return
	}

	config.AddHistory(sh.HistoryPath, line)
	sh.Recent = append(sh.Recent, line)
	sh.RunText(line)
}
