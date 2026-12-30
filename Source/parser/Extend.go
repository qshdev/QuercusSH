//go:build !native || windows

package parser

import (
	"strings"

	"quercus/Source/system"
)

/*
	EXTEND: the lines of a script, only in the RAM
*/

type Script struct {
	text string
}

func OpenScript(line string) *Script { //nil = it doesn't end in \
	if line == `\` {
		return &Script{}
	}
	if !endsOpen(line) {
		return nil
	}
	return &Script{text: line + "\n"}
}

func endsOpen(line string) bool { //ls \ yes, ls \\ no
	if system.IsWindows { //windows: C:\ is a path
		return strings.HasSuffix(line, ` \`)
	}

	slashes := len(line) - len(strings.TrimRight(line, `\`))
	return slashes%2 == 1
}

func (s *Script) Add(line string) (run bool) {
	if strings.EqualFold(strings.TrimSpace(line), "run") {
		return true
	}

	s.text += line + "\n"
	return false
}

func (s *Script) Text() string {
	if system.IsWindows { //powershell doesn't join lines with \
		return strings.ReplaceAll(s.text, " \\\n", " ")
	}
	return s.text
}

func (s *Script) Close() {} //only rust needs it
