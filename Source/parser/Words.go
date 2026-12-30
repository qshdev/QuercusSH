package parser

import (
	"io"
	"os"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"

	"quercus/Source/system"
)

/*
	WORDS: cat ~/*.txt $HOME $(ls) -> what they really are
*/

type Values struct { //the shell knows them
	Variable func(name string) string
	Output   func(command string) string // $(command)
	Special  bool                        //"\n" is a new line
}

func (s *Step) Words(values Values) ([]string, error) {
	config := &expand.Config{
		Env: expand.FuncEnviron(values.Variable),
		CmdSubst: func(out io.Writer, sub *syntax.CmdSubst) error {
			_, err := io.WriteString(out, values.Output(s.inside(sub)))
			return err
		},
	}

	var words []string

	for _, a := range s.call.Assigns { //NAME=value
		value, err := expand.Literal(config, a.Value)
		if err != nil {
			return nil, err
		}
		words = append(words, a.Name.Value+"="+showSlash(value))
	}

	for _, word := range s.call.Args {
		if values.Special {
			addSpecial(word)
		}

		found, err := expandWord(config, word, values.Variable)
		if err != nil {
			return nil, err
		}
		words = append(words, found...)
	}

	return words, nil
}

func (s *Step) inside(sub *syntax.CmdSubst) string { //$(ls) -> ls
	start := position(sub.Left) + len("$(")
	if sub.Backquotes {
		start--
	}
	return s.line[start:position(sub.Right)]
}

func expandWord(config *expand.Config, word *syntax.Word, variable func(string) string) ([]string, error) {
	glob, hidden := false, false

	for i, part := range word.Parts {
		switch part := part.(type) {
		case *syntax.Lit:
			if strings.ContainsAny(part.Value, "*?[") {
				glob = true
			}
			if strings.HasPrefix(part.Value, ".") || strings.Contains(part.Value, "/.") {
				hidden = true
			}
		case *syntax.ParamExp: //$file is one word, even with spaces
			if variable(part.Param.Value) != "" {
				word.Parts[i] = &syntax.DblQuoted{Parts: []syntax.WordPart{part}}
			}
		}
	}

	if system.IsWindows { //src\*.go or ~\src
		for i, part := range word.Parts {
			lit, ok := part.(*syntax.Lit)
			if ok && (glob || i == 0 && strings.HasPrefix(lit.Value, "~")) {
				lit.Value = strings.ReplaceAll(lit.Value, windowsSlash, "/")
			}
		}
	}

	config.ReadDir2 = os.ReadDir //for *.txt
	if !hidden {
		config.ReadDir2 = visibleFiles
	}

	found, err := expand.Fields(config, word)
	for i, text := range found {
		found[i] = showSlash(text)
		if glob && strings.HasPrefix(text, "-") && exists(text) { //file, not a flag
			found[i] = "./" + text
		}
	}
	return found, err
}

func visibleFiles(dir string) ([]os.DirEntry, error) { //[!a]* isn't for .git
	files, err := os.ReadDir(dir)
	return slices.DeleteFunc(files, func(file os.DirEntry) bool {
		return strings.HasPrefix(file.Name(), ".")
	}), err
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
