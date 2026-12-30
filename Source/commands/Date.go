package commands

import (
	"fmt"
	"strings"
	"time"
)

/*
	DATE: +%d-%m-%Y for systems without date
*/

var dateLetters = map[byte]string{
	'Y': "2006", 'y': "06", 'm': "01", 'd': "02", 'e': "_2", 'j': "002",
	'H': "15", 'I': "03", 'M': "04", 'S': "05", 'p': "PM",
	'A': "Monday", 'a': "Mon", 'B': "January", 'b': "Jan", 'h': "Jan",
	'Z': "MST", 'z': "-0700", 'N': ".000000000",
	'F': "2006-01-02", 'T': "15:04:05", 'R': "15:04", 'D': "01/02/06",
}

func formatDate(format string, now time.Time) string {
	out := ""

	for i := 0; i < len(format); i++ {
		if format[i] != '%' || i+1 == len(format) {
			out += format[i : i+1]
			continue
		}

		i++
		layout, ok := dateLetters[format[i]]

		switch {
		case ok:
			out += strings.TrimPrefix(now.Format(layout), ".") //the . of %N
		case format[i] == 's':
			out += fmt.Sprint(now.Unix())
		case format[i] == 'n':
			out += "\n"
		case format[i] == 't':
			out += "\t"
		case format[i] == '%':
			out += "%"
		default: //we don't know it
			out += format[i-1 : i+1]
		}
	}

	return out
}
