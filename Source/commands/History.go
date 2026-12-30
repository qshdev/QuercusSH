package commands

import (
	"fmt"

	"quercus/Source/color"
	"quercus/Source/config"
	"quercus/Source/parser"
	"quercus/Source/shell"
)

func showHistory(sh *shell.Shell, args []string) { //Show recent history & total typed commands
	flags, pos := parser.SplitFlags(args)

	if len(pos) > 0 {
		sh.PrintUsage("history", "too many arguments.")
		return
	}

	if f := parser.UnknownFlag(flags, "-t", "-p"); f != "" {
		sh.PrintUsage("history", fmt.Sprintf("unknown flag %q.", f))
		return
	}

	showTotal := parser.HasFlag(flags, "-t")
	showPath := parser.HasFlag(flags, "-p")

	total, err := readLines(sh.HistoryPath, false)
	if err != nil {
		sh.PrintError(err)
		return
	}

	if total == 0 {
		sh.PrintUsage("history", "no history yet.")
		return
	}

	if showPath {
		fmt.Printf("%s: %s\n", color.Paint(color.BLUE, "path"), sh.HistoryPath)
	}

	if !showTotal { //-t is only the total
		if _, err := readLines(sh.HistoryPath, true); err != nil {
			sh.PrintError(err)
			return
		}
	}

	if showTotal || !showPath {
		fmt.Printf("%s typed: %d\n", color.Paint(color.BLUE, "total"), total)
	}
}

func resetHistory(sh *shell.Shell, _ []string) { //clear history commands
	if err := config.ClearHistory(sh.HistoryPath); err != nil {
		sh.PrintError(err)
		return
	}

	sh.Recent = nil
	fmt.Printf("%s.\n", color.Paint(color.GREEN, "Done"))
}
