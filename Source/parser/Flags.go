package parser

import (
	"slices"
	"strconv"
	"strings"
)

/*
	FLAGS
*/

func SplitFlags(args []string) (flags []string, pos []string) {
	for i, a := range args {
		_, notNumber := strconv.Atoi(a) //negative number

		switch {
		case a == "--":
			return flags, append(pos, args[i+1:]...)
		case len(a) < 2 || a[0] != '-' || notNumber == nil:
			pos = append(pos, a)
		case strings.HasPrefix(a, "--"):
			flags = append(flags, a)
		default:
			for _, letter := range a[1:] { //one by one
				flags = append(flags, "-"+string(letter))
			}
		}
	}

	return flags, pos
}

func HasFlag(flags []string, f string) bool {
	return slices.Contains(flags, f)
}

func UnknownFlag(flags []string, known ...string) string {
	for _, f := range flags {
		if !HasFlag(known, f) {
			return f
		}
	}
	return ""
}
