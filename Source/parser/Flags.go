package parser

import (
	"slices"
	"strconv"
	"strings"
)

/*
	FLAGS
*/

func SplitFlags(args []string) (flags []string, pos []string) { //separate flags from normal args
	for i, a := range args {
		_, notNumber := strconv.Atoi(a) //-5 isn't a flag

		switch {
		case a == "--": //the rest is normal
			return flags, append(pos, args[i+1:]...)
		case len(a) < 2 || a[0] != '-' || notNumber == nil:
			pos = append(pos, a)
		case strings.HasPrefix(a, "--"): //long flag: keep as is
			flags = append(flags, a)
		default:
			for _, letter := range a[1:] { //-la -> -l, -a
				flags = append(flags, "-"+string(letter))
			}
		}
	}

	return flags, pos
}

func HasFlag(flags []string, f string) bool {
	return slices.Contains(flags, f)
}

func UnknownFlag(flags []string, known ...string) string { //"" = all ok
	for _, f := range flags {
		if !HasFlag(known, f) {
			return f
		}
	}
	return ""
}
