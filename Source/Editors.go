package main

import (
	"fmt"
	"os"
	"os/exec"
)

/*
	EDITOR FUNCS
*/

type editorSpec struct {
	names []string
	args  []string
}

var autoEditor = []editorSpec{ //when no flags --
	{names: []string{"nvim"}},
	{names: []string{"vim"}},
	{names: []string{"hx", "helix"}},
	{names: []string{"micro"}},
	{names: []string{"code", "code-insiders"}, args: []string{"-w"}},
	{names: []string{"codium"}, args: []string{"-w"}},
	{names: []string{"zed"}, args: []string{"--wait"}},
	{names: []string{"subl"}, args: []string{"-w"}},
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
}

var editorFlags = map[string]editorSpec{
	"--nvim":      editorSpec{names: []string{"nvim"}},
	"--vim":       editorSpec{names: []string{"vim"}},
	"--vi":        editorSpec{names: []string{"vi"}},
	"--nano":      editorSpec{names: []string{"nano"}},
	"--micro":     editorSpec{names: []string{"micro"}},
	"--helix":     editorSpec{names: []string{"hx", "helix"}},
	"--hx":        editorSpec{names: []string{"hx", "helix"}},
	"--code":      editorSpec{names: []string{"code", "code-insiders"}, args: []string{"-w"}},
	"--codium":    editorSpec{names: []string{"codium"}, args: []string{"-w"}},
	"--zed":       editorSpec{names: []string{"zed"}, args: []string{"--wait"}},
	"--subl":      editorSpec{names: []string{"subl"}, args: []string{"-w"}},
	"--emacs":     editorSpec{names: []string{"emacs"}},
	"--notepad":   editorSpec{names: []string{"notepad"}},
	"--notepadpp": editorSpec{names: []string{"notepad++"}},
	"--kate":      editorSpec{names: []string{"kate"}},
	"--gedit":     editorSpec{names: []string{"gedit"}},
	"--geany":     editorSpec{names: []string{"geany"}},
	"--mousepad":  editorSpec{names: []string{"mousepad"}},
	"--leafpad":   editorSpec{names: []string{"leafpad"}},
}

func runEditor(spec editorSpec, file []string) bool {
	var bin string
	for _, n := range spec.names {
		if p, err := exec.LookPath(n); err == nil {
			bin = p
			break
		}
	}

	if bin == "" {
		return false //not installed
	}

	args := append([]string{}, spec.args...)
	args = append(args, file...)

	cmd := exec.Command(bin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("%sError%s: %q\n", RED, RESET, err)
	}

	return true //after all
}

func openEditor(files ...string) bool {
	if len(files) == 0 {
		return false
	}

	for _, spec := range autoEditor {
		if runEditor(spec, files) {
			return true
		}
	}

	return false
}
