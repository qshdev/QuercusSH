package parser

import (
	"strconv"

	"mvdan.cc/sh/v3/syntax"
)

/*
	SPECIAL: \n \t ... in echo, only in quotes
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

func addSpecial(word *syntax.Word) {
	for _, part := range word.Parts {
		switch part := part.(type) {
		case *syntax.SglQuoted:
			part.Value = replaceSpecial(part.Value, `\`)
		case *syntax.DblQuoted:
			for _, inside := range part.Parts {
				if lit, ok := inside.(*syntax.Lit); ok {
					lit.Value = replaceSpecial(lit.Value, `\\`) //"" removes one \ later
				}
			}
		}
	}
}

func replaceSpecial(text, slash string) string {
	text = showSlash(text)
	out := ""

	for text != "" {
		char, size := specialChar(text)
		switch {
		case size == 0: //normal letter
			char, size = text[:1], 1
		case char == `\`:
			char = slash
		}
		out += char
		text = text[size:]
	}

	return hideSlash(out)
}

func specialChar(s string) (text string, size int) { //size 0 = isn't special
	if len(s) < 2 || s[0] != '\\' {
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
