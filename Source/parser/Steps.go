package parser

import (
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"

	"quercus/Source/system"
)

/*
	STEPS: cd a && ls | wc -> first "cd a", then "ls | wc"
*/

type Step struct {
	Op    string //what goes before: && || or nothing
	Start int    //where it is in the line
	Text  string
	Rest  string //this step & the next ones
	ForSh bool   //for, if, source ... sh needs all the rest

	Before  string // ! history -t | wc -> "! "
	Command string // "history -t"
	After   string // " | wc"

	line string
	call *syntax.CallExpr //nil = there isn't a normal command
}

var changeSh = map[string]bool{ //the next steps need the same sh
	"set": true, "source": true, ".": true, "eval": true, "trap": true, "exec": true,
	"shopt": true, "umask": true, "ulimit": true, "readonly": true, "local": true, "read": true, "shift": true,
	"[[": true, "function": true, "select": true, //only bash knows them
}

const windowsSlash = "\x1f" //in windows \ is for paths, the parser can't see it

func hideSlash(text string) string {
	if system.IsWindows {
		return strings.ReplaceAll(text, `\`, windowsSlash)
	}
	return text
}

func showSlash(text string) string {
	if system.IsWindows {
		return strings.ReplaceAll(text, windowsSlash, `\`)
	}
	return text
}

func Split(line string) ([]Step, error) {
	parser := syntax.NewParser(syntax.Variant(syntax.LangPOSIX))
	file, err := parser.Parse(strings.NewReader(hideSlash(line)), "")
	if err != nil {
		return nil, err
	}

	var steps []Step
	for _, stmt := range file.Stmts {
		steps = addSteps(steps, line, "", stmt)
	}
	return steps, nil
}

func addSteps(steps []Step, line, op string, stmt *syntax.Stmt) []Step {
	two, ok := stmt.Cmd.(*syntax.BinaryCmd)
	if ok && two.Op != syntax.Pipe && !stmt.Background { //a && b
		steps = addSteps(steps, line, op, two.X)
		return addSteps(steps, line, two.Op.String(), two.Y)
	}
	return append(steps, newStep(line, op, stmt))
}

func newStep(line, op string, stmt *syntax.Stmt) Step {
	start, end := position(stmt.Pos()), position(stmt.End())
	if stmt.Semicolon.IsValid() && !stmt.Background { //without the ;
		end = position(stmt.Semicolon)
	}

	step := Step{Op: op, Start: start, Text: line[start:end], Rest: line[start:], ForSh: needsSh(stmt), line: line}

	first := firstCommand(stmt)
	call, ok := first.Cmd.(*syntax.CallExpr)
	if !ok {
		return step
	}

	from, to := position(call.Pos()), position(call.End())
	for _, r := range first.Redirs { //echo a > file
		if at := position(r.Pos()); at > from {
			to = min(to, at)
		}
	}

	step.call = call
	step.Before, step.Command, step.After = line[start:from], line[from:to], line[to:end]
	step.ForSh = step.ForSh || changeSh[step.Name()]
	return step
}

func position(pos syntax.Pos) int {
	return int(pos.Offset())
}

func firstCommand(stmt *syntax.Stmt) *syntax.Stmt { //a | b | c -> a
	for {
		pipe, ok := stmt.Cmd.(*syntax.BinaryCmd)
		if !ok || pipe.Op != syntax.Pipe {
			return stmt
		}
		stmt = pipe.X
	}
}

func needsSh(stmt *syntax.Stmt) bool {
	switch stmt.Cmd.(type) {
	case nil, *syntax.CallExpr, *syntax.BinaryCmd, *syntax.Subshell:
	default: //for, if, hello() ...
		return true
	}

	heredoc := false //cat << END
	syntax.Walk(stmt, func(node syntax.Node) bool {
		if r, ok := node.(*syntax.Redirect); ok && r.Hdoc != nil {
			heredoc = true
		}
		return true
	})
	return heredoc
}

/*
	What a step has
*/

func (s *Step) Name() string { //"" = no name, or it has variables
	if s.call == nil || len(s.call.Assigns) > 0 {
		return ""
	}
	return written(s.call.Args[0])
}

func (s *Step) IsAlone() bool { //no pipes, no > file
	return s.call != nil && s.Command == s.Text
}

func (s *Step) IsAssignment() bool { //NAME=value
	return s.call != nil && len(s.call.Args) == 0
}

func (s *Step) HasArgs() bool {
	return s.call != nil && len(s.call.Args) > 1
}

func (s *Step) Flags() []string { //only what is written, -$x isn't here
	var args []string
	for _, word := range s.call.Args[1:] {
		args = append(args, written(word))
	}
	flags, _ := SplitFlags(args)
	return flags
}

func (s *Step) Rename(name string) string { //rm a.txt -> rm -y a.txt
	return name + s.Command[s.nameSize():]
}

func (s *Step) nameSize() int { //with its quotes
	return position(s.call.Args[0].End()) - position(s.call.Pos())
}

func written(word *syntax.Word) string { //"rm" or \rm -> rm, "" = it has variables
	fixed := true
	syntax.Walk(word, func(node syntax.Node) bool {
		switch node.(type) {
		case *syntax.ParamExp, *syntax.CmdSubst, *syntax.ArithmExp:
			fixed = false
		}
		return fixed
	})
	if !fixed {
		return ""
	}

	texts, err := expand.Fields(&expand.Config{}, word)
	if err != nil || len(texts) != 1 {
		return ""
	}
	return showSlash(texts[0])
}
