package parser

import (
	"strconv"
	"strings"
)

/*
	FLAGS
*/

func SplitFlags(args []string) (flags []string, pos []string) { //separate flags from normal args
	for i, a := range args { //walk every arg
		if a == "--" { //the rest is normal
			return flags, append(pos, args[i+1:]...)
		}

		if strings.HasPrefix(a, "-") && len(a) > 1 { //looks like a flag
			if _, err := strconv.Atoi(a); err == nil { //negative isn't a flag
				pos = append(pos, a)
				continue
			}

			if strings.HasPrefix(a, "--") { //long flag: keep as is
				flags = append(flags, a)
				continue
			}

			for _, ch := range a[1:] { //-la -> -l, -a
				flags = append(flags, "-"+string(ch))
			}

			continue
		}

		pos = append(pos, a) //normal arg
	}

	return flags, pos
}

func HasFlag(flags []string, f string) bool { //true if f is in list
	for _, x := range flags { //wlk flags
		if x == f {
			return true
		}
	}
	return false
}

func UnknownFlag(flags []string, known ...string) string { //"" = all ok
	for _, f := range flags {
		if !HasFlag(known, f) {
			return f
		}
	}
	return ""
}
