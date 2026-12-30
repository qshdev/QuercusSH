//go:build native && !windows

package parser

import (
	"quercus/Source/native"
)

/*
	RUST version of Operators.go, Compound.go, Variables.go & Glob.go
*/

func SplitFirst(line string) (first, op, rest string) { //cut in the first && || ;
	end, next := native.FirstStep(line)
	return line[:end], line[end:next], line[next:]
}

func pipeStart(step string) int { //first | < > &
	return native.PipeStart(step)
}

func StripComment(line string) string { //ls #this part
	return line[:native.CommentStart(line)]
}

func IsCompound(step string) bool { //for, if ...
	return native.IsCompound(step)
}

func variableSize(s string) int { //-1 = not closed
	return native.VariableSize(s)
}

func findFiles(pattern string) []string { //*.txt
	return native.FindFiles(pattern)
}
