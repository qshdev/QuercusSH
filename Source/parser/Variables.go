package parser

import (
	"strings"
)

/*
	VARIABLES: $VAR ${VAR} $? $(command) `command`
*/

func isCommand(raw string) bool {
	return raw[0] == '`' || strings.HasPrefix(raw, "$(")
}

func variableSize(s string) int { //-1 = not closed
	if s[0] == '`' {
		return closeAt(s, 1, '`')
	}

	if len(s) == 1 {
		return 1 //only $
	}

	switch s[1] {
	case '?':
		return 2
	case '{':
		return closeAt(s, 2, '}')
	case '(':
		return closeParen(s)
	}

	size := 1
	for size < len(s) && isNameChar(s[size], size == 1) {
		size++
	}
	return size
}

func closeAt(s string, from int, end byte) int {
	i := strings.IndexByte(s[from:], end)
	if i < 0 {
		return -1
	}
	return from + i + 1
}

func closeParen(s string) int { //$(a (b) c)
	depth := 0
	var quote byte

	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case escapes && c == '\\' && quote != '\'':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}

	return -1
}
