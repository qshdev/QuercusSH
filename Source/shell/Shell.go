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

const NoUser = "NOUSER" //when the enviroment has no user

/*
	SHELL: all the data of a session
*/

type Shell struct {
	Version  string
	User     string
	Hostname string

	userColor  string //-|
	pathColor  string // }-- edit in quercus.json
	inputColor string //-|

	ConfigPath  string
	HistoryPath string

	in       *bufio.Reader    //reader, if no terminal
	editor   *terminal.Editor //nil if no terminal
	Recent   terminal.History //for up & down
	Aliases  map[string]string
	Commands []Command //for help
	lookup   map[string]*Command
	Done     bool //true after exit

	Status      int  //0 = ok
	interrupted bool //by ^C

	interactive  atomic.Bool  //--|
	childRunning atomic.Bool  //  }-- for signals
	childEnded   atomic.Int64 //--|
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
	sh.Recent, _ = config.ReadHistory(sh.HistoryPath)

	return sh
}

func (sh *Shell) Run() { //Main bucle
	sh.editor = terminal.NewEditor(&sh.Recent)
	sh.interactive.Store(sh.editor != nil)

	for !sh.Done {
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
		fmt.Printf("%s: Something went wrong.\n Exiting . . .\n", color.Paint(color.RED, "Error"))
		return "exit"
	}

	return line
}

func (sh *Shell) ask(prompt string) (line string, interrupted bool, err error) {
	if sh.editor != nil {
		line, interrupted, err = sh.editor.Read(prompt)
	} else {
		fmt.Print(prompt)
		line, err = sh.in.ReadString('\n')
	}

	return strings.TrimSpace(line), interrupted, err
}

func (sh *Shell) Confirm() bool { //^C, ^D = no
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

		fmt.Printf("%s, try again.\n", color.Paint(color.YELLOW, "Invalid option"))
	}
}

func (sh *Shell) execute(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}

	config.AddHistory(sh.HistoryPath, line)
	sh.Recent = append(sh.Recent, line)
	sh.interrupted = false
	sh.RunText(line)
}

func (sh *Shell) RunText(line string) { //ready to run
	sh.runLine(sh.replaceAliases(parser.StripComment(line)))
}
