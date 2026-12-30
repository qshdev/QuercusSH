package parser

import (
	"strconv"
)

/*
	SPECIAL: \n \t ... in echo
*/

var specialChars = map[byte]string{
	'n':  "\n",   //new line
	't':  "\t",   //tab
	'r':  "\r",   //go to the start
	'b':  "\b",   //go back
	'a':  "\a",   //beep
	'e':  "\033", //colors: \e[31m
	'\\': "\\",
}

func specialChar(s string) (text string, size int) { //size 0 = isn't special
	if len(s) < 2 {
		return "", 0
	}

	if text, ok := specialChars[s[1]]; ok {
		return text, 2
	}

	size = 1 //\033, numbers from 0 to 7
	for size < len(s) && size < 4 && s[size] >= '0' && s[size] <= '7' {
		size++
	}

	n, err := strconv.ParseUint(s[1:size], 8, 8)
	if err != nil {
		return "", 0
	}
	return string(rune(n)), size
}
