package main

import (
	"fmt"
	"math/rand"
)

/*
	Ansi colors
*/

const (
	RED     string = "\033[31m"
	GREEN   string = "\033[32m"
	YELLOW  string = "\033[33m"
	BLUE    string = "\033[34m"
	MAGENTA string = "\033[35m"
	RESET   string = "\033[0m"
	WHITE   string = "\033[37m"
)

var colorMap = map[string]string{ //available colors in json
	"RED":     RED,
	"GREEN":   GREEN,
	"YELLOW":  YELLOW,
	"BLUE":    BLUE,
	"MAGENTA": MAGENTA,
	"WHITE":   WHITE,
	"RESET":   RESET,
}

func paint(color, text string) string {
	return color + text + RESET
}

func randomColor() string {
	clrs := []string{RED, GREEN, YELLOW, BLUE, MAGENTA}
	return clrs[rand.Intn(len(clrs))]
}

/*
	Messages
*/

func (sh *Shell) printError(err error) { //something failed
	sh.status = 1
	fmt.Printf("%s: %q\n", paint(RED, "Error"), err)
}

func (sh *Shell) printErrorText(msg string) {
	sh.status = 1
	fmt.Printf("%s: %s\n", paint(RED, "Error"), msg)
}

func (sh *Shell) printUsage(cmd, msg string) { //the command was typed wrong
	sh.status = 1
	fmt.Printf("%s: %s\n", paint(YELLOW, cmd), msg)
}

func humanSize(n int64) string { //b, kb, mb, gb, rounded
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%dgb", n>>30)
	case n >= 1<<20:
		return fmt.Sprintf("%dmb", n>>20)
	case n >= 1<<10:
		return fmt.Sprintf("%dkb", n>>10)
	default:
		return fmt.Sprintf("%db", n)
	}
}
