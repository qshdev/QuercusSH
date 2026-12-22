package main

import (
	"strconv"
	"strings"
)

/*

	FLAG FUNCTIONS

*/

func splitFlags(args []string) (flags []string, pos []string) { //separate flags from normal args
	for _, a := range args { //walk every arg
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

func hasFlag(flags []string, f string) bool { //true if f is in list
	for _, x := range flags { //wlk flags
		if x == f {
			return true
		}
	}
	return false
}
