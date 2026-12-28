package main

import (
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
	"--nvim":      {names: []string{"nvim"}},
	"--vim":       {names: []string{"vim"}},
	"--vi":        {names: []string{"vi"}},
	"--nano":      {names: []string{"nano"}},
	"--micro":     {names: []string{"micro"}},
	"--helix":     {names: []string{"hx", "helix"}},
	"--hx":        {names: []string{"hx", "helix"}},
	"--code":      {names: []string{"code", "code-insiders"}, args: []string{"-w"}},
	"--codium":    {names: []string{"codium"}, args: []string{"-w"}},
	"--zed":       {names: []string{"zed"}, args: []string{"--wait"}},
	"--subl":      {names: []string{"subl"}, args: []string{"-w"}},
	"--emacs":     {names: []string{"emacs"}},
	"--notepad":   {names: []string{"notepad"}},
	"--notepadpp": {names: []string{"notepad++"}},
	"--kate":      {names: []string{"kate"}},
	"--gedit":     {names: []string{"gedit"}},
	"--geany":     {names: []string{"geany"}},
	"--mousepad":  {names: []string{"mousepad"}},
	"--leafpad":   {names: []string{"leafpad"}},
}

func (sh *Shell) runEditor(spec editorSpec, files []string) bool { //false if not installed
	for _, n := range spec.names {
		if bin, err := exec.LookPath(n); err == nil {
			args := append([]string{}, spec.args...)
			sh.runProgram(bin, append(args, files...)...)
			return true
		}
	}

	return false
}

func (sh *Shell) openEditor(files ...string) bool { //first installed editor
	for _, spec := range autoEditor {
		if sh.runEditor(spec, files) {
			return true
		}
	}

	return false
}
