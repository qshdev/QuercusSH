//go:build !native || windows

package parser

import (
	"strings"
)

/*
	OPERATORS: && || ; | < > &
*/

func plainChars(line string) []bool { //true = out of quotes, \ and ( )
	plain := make([]bool, len(line))
	var quote byte
	depth := 0

	for i := 0; i < len(line); i++ {
		c := line[i]

		switch {
		case escapes && c == '\\' && quote != '\'':
			i++ //skip the escaped one
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"' || c == '`':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			if depth > 0 {
				depth--
			}
		default:
			plain[i] = depth == 0
		}
	}

	return plain
}

func SplitFirst(line string) (first, op, rest string) { //cut in the first && || ;
	plain := plainChars(line)

	for i := range plain {
		if !plain[i] {
			continue
		}

		if line[i] == ';' {
			return line[:i], ";", line[i+1:]
		}

		if two := line[i:min(i+2, len(line))]; two == "&&" || two == "||" {
			return line[:i], two, line[i+2:]
		}
	}

	return line, "", ""
}

func pipeStart(step string) int { //first | < > &
	for i, ok := range plainChars(step) {
		if ok && strings.IndexByte("|<>&", step[i]) >= 0 {
			return i
		}
	}

	return len(step)
}

func StripComment(line string) string { //ls #this part
	for i, ok := range plainChars(line) {
		if ok && line[i] == '#' && (i == 0 || strings.IndexByte(" \t;|&", line[i-1]) >= 0) {
			return line[:i]
		}
	}

	return line
}
