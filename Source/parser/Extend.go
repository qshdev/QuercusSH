//go:build !native || windows

package parser

import (
	"strings"

	"quercus/Source/system"
)

/*
	EXTEND
*/

func EndsOpen(line string) bool { //ends with a slash
	if system.IsWindows { //windows paths
		return line == `\` || strings.HasSuffix(line, ` \`)
	}

	slashes := len(line) - len(strings.TrimRight(line, `\`))
	return slashes%2 == 1
}

func IsRun(line string) bool {
	return strings.EqualFold(strings.TrimSpace(line), "run")
}
