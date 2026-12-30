package color

import (
	"math/rand"
	"strings"
)

/*
	Ansi colors
*/

var (
	RED     = "\033[31m"
	GREEN   = "\033[32m"
	YELLOW  = "\033[33m"
	BLUE    = "\033[34m"
	MAGENTA = "\033[35m"
	WHITE   = "\033[37m"
	RESET   = "\033[0m"
)

var names = map[string]*string{ //available colors in json
	"RED":     &RED,
	"GREEN":   &GREEN,
	"YELLOW":  &YELLOW,
	"BLUE":    &BLUE,
	"MAGENTA": &MAGENTA,
	"WHITE":   &WHITE,
	"RESET":   &RESET,
}

func Disable() { //help > file: only text
	for _, code := range names {
		*code = ""
	}
}

func ByName(name string) (code string, ok bool) { //"blue" -> BLUE
	if code, ok := names[strings.ToUpper(name)]; ok {
		return *code, true
	}
	return "", false
}

func Paint(color, text string) string {
	return color + text + RESET
}

func Random() string {
	clrs := []string{RED, GREEN, YELLOW, BLUE, MAGENTA}
	return clrs[rand.Intn(len(clrs))]
}
