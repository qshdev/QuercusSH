package commands

import (
	"slices"
	"strings"

	"quercus/Source/parser"
	"quercus/Source/shell"
	"quercus/Source/system"
)

/*
	EDITORS: the first installed wins, so the order matters
*/

type editor struct {
	names []string
	wait  string //flag to wait until you close it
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

func (e *editor) open(sh *shell.Shell, files []string) bool { //false if not installed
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

func editorByFlag(flag string) *editor { //--vim, nil = unknown
	name, ok := strings.CutPrefix(flag, "--")

	for i := range editors {
		if ok && slices.Contains(editors[i].names, name) {
			return &editors[i]
		}
	}
	return nil
}

func openEditor(sh *shell.Shell, files ...string) bool { //first installed editor
	for i := range editors {
		if editors[i].open(sh, files) {
			return true
		}
	}

	sh.PrintErrorText("no editor found in path.")
	return false
}

/*
	Commands that open an editor
*/

func nano(sh *shell.Shell, args []string) { //Nano editor
	sh.RunProgram("nano", args...)
}

func nvim(sh *shell.Shell, args []string) { //Nvim editor
	sh.RunProgram(system.FirstInstalled("nvim", "vim"), args...)
}

func editConfig(sh *shell.Shell, _ []string) { //open json config & apply changes
	if openEditor(sh, sh.ConfigPath) {
		sh.LoadConfig()
	}
}

func openHistory(sh *shell.Shell, _ []string) { //open history file with available editor
	openEditor(sh, sh.HistoryPath)
}

func openFile(sh *shell.Shell, args []string) {
	flags, files := parser.SplitFlags(args)

	if len(files) == 0 {
		sh.PrintUsage("openfile", "not enough arguments.")
		return
	}

	var chosen *editor

	for _, f := range flags {
		e := editorByFlag(f)
		if e == nil {
			sh.PrintUsage("openfile", "unknown flag.")
			return
		}

		if chosen != nil && chosen != e {
			sh.PrintUsage("openfile", "too many arguments.")
			return
		}

		chosen = e
	}

	if chosen == nil {
		openEditor(sh, files...)
	} else if !chosen.open(sh, files) {
		sh.PrintErrorText("editor not found in path.")
	}
}
