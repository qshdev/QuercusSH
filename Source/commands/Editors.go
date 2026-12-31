package commands

import (
	"fmt"
	"slices"
	"strings"

	"quercus/Source/parser"
	"quercus/Source/shell"
	"quercus/Source/system"
)

/*
	EDITORS
*/

type editor struct {
	names []string
	wait  string
}

var editors = []editor{
	{names: []string{"nvim"}},
	{names: []string{"vim"}},
	{names: []string{"hx", "helix"}},
	{names: []string{"micro"}},
	{names: []string{"code", "code-insiders"}, wait: "-w"},
	{names: []string{"codium"}, wait: "-w"},
	{names: []string{"zed"}, wait: "--wait"},
	{names: []string{"subl"}, wait: "-w"},
	{names: []string{"emacs"}},
	{names: []string{"nano"}},
	{names: []string{"vi"}},
	{names: []string{"ed"}},
	{names: []string{"kate"}},
	{names: []string{"gedit"}},
	{names: []string{"geany"}},
	{names: []string{"mousepad"}},
	{names: []string{"leafpad"}},
	{names: []string{"notepad"}}, //windows fallbk
	{names: []string{"notepad++", "notepadpp"}},
}

func (e *editor) open(sh *shell.Shell, files []string) bool {
	name := system.FirstInstalled(e.names...)
	if !system.IsInstalled(name) {
		return false
	}

	if e.wait != "" {
		files = append([]string{e.wait}, files...)
	}
	sh.RunProgram(name, files...)
	return true
}

func editorByFlag(flag string) *editor { //find it by name
	name, ok := strings.CutPrefix(flag, "--")

	for i := range editors {
		if ok && slices.Contains(editors[i].names, name) {
			return &editors[i]
		}
	}
	return nil
}

func openEditor(sh *shell.Shell, files ...string) bool {
	for i := range editors {
		if editors[i].open(sh, files) {
			return true
		}
	}

	sh.PrintErrorText("no editor found in path")
	return false
}

/*
	COMMANDS
*/

func editConfig(sh *shell.Shell, _ []string) {
	if openEditor(sh, sh.ConfigPath) {
		sh.LoadConfig()
	}
}

func openHistory(sh *shell.Shell, _ []string) {
	openEditor(sh, sh.HistoryPath)
}

func openFile(sh *shell.Shell, args []string) {
	flags, files := parser.SplitFlags(args)

	if !hasArgs(sh, "openfile", files) {
		return
	}

	var chosen *editor

	for _, f := range flags {
		e := editorByFlag(f)
		if e == nil {
			sh.PrintUsage("openfile", fmt.Sprintf("unknown flag %q", f))
			return
		}

		if chosen != nil && chosen != e {
			sh.PrintUsage("openfile", "too many arguments")
			return
		}

		chosen = e
	}

	if chosen == nil {
		openEditor(sh, files...)
	} else if !chosen.open(sh, files) {
		sh.PrintErrorText("editor not found in path")
	}
}
