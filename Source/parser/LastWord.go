package parser

import (
	"strings"

	"quercus/Source/system"
)

/*
	LAST WORD
*/

func LastWord(line string) (start int, text string, first bool) { //without quotes
	first = true
	quote, escaped := ' ', false

	for i, c := range line {
		switch {
		case escaped:
			text += string(c)
			escaped = false
		case c == '\\' && quote != '\'' && !system.IsWindows:
			escaped = true
		case quote != ' ' && c == quote:
			quote = ' '
		case quote != ' ':
			text += string(c)
		case c == '"' || c == '\'':
			quote = c
		case strings.ContainsRune("|&;(", c): //a new command
			start, text, first = i+1, "", true
		case strings.ContainsRune(" \t<>)", c):
			first = first && start == i && c != '>' && c != '<'
			start, text = i+1, ""
		default:
			text += string(c)
		}
	}
	return start, text, first
}
