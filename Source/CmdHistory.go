package main

import (
	"fmt"
	"os"
	"strings"
)

func (sh *Shell) recordHistory(line string) { //write typed command in history file
	f, err := os.OpenFile(sh.historyPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)

	if err != nil {
		return //shh
	}

	defer f.Close()
	_, _ = f.WriteString(line + "\n")
}

func (sh *Shell) readHistory() ([]string, error) { //no file = no history
	data, err := os.ReadFile(sh.historyPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	content := strings.TrimRight(string(data), "\n")
	if content == "" {
		return nil, nil
	}

	return strings.Split(content, "\n"), nil
}

func history(sh *Shell, args []string) { //Show recent history & total typed commands
	flags, pos := splitFlags(args)

	if len(pos) > 0 {
		sh.printUsage("history", "too many arguments.")
		return
	}

	if f := unknownFlag(flags, "-t", "-p"); f != "" {
		sh.printUsage("history", fmt.Sprintf("unknown flag %q.", f))
		return
	}

	showTotal := hasFlag(flags, "-t")
	showPath := hasFlag(flags, "-p")

	lines, err := sh.readHistory()
	if err != nil {
		sh.printError(err)
		return
	}

	if len(lines) == 0 {
		sh.printUsage("history", "no history yet.")
		return
	}

	if showPath {
		fmt.Printf("%s: %s\n", paint(BLUE, "path"), sh.historyPath)
	}

	if !showTotal { //-t is only the total
		for i, line := range lines {
			fmt.Printf("%s%d%s> %s\n", GREEN, i+1, RESET, line)
		}
	}

	if showTotal || !showPath {
		fmt.Printf("%s typed: %d\n", paint(BLUE, "total"), len(lines))
	}
}

func resetHistory(sh *Shell, _ []string) { //clear history commands
	if err := os.Remove(sh.historyPath); err != nil && !os.IsNotExist(err) {
		sh.printError(err)
		return
	}

	if err := os.WriteFile(sh.historyPath, nil, 0600); err != nil {
		sh.printError(err)
		return
	}

	sh.recent = nil
	fmt.Printf("%s.\n", paint(GREEN, "Done"))
}
