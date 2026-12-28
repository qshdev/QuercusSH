package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (sh *Shell) prompt() string {
	path := "Unknown"
	if wd, err := os.Getwd(); err == nil {
		home, _ := os.UserHomeDir()
		path = shortenPath(filepath.ToSlash(wd), filepath.ToSlash(home))
	}

	who := paint(sh.userColor, sh.Hostname)
	if sh.User != noUser {
		who = paint(sh.userColor, sh.User) + "@" + who
	}

	status := ""
	if sh.status != 0 { //the last command failed
		status = paint(RED, strconv.Itoa(sh.status)) + " "
	}

	return fmt.Sprintf("%s [%s] %s%s ", who, paint(sh.pathColor, path), status, paint(sh.inputColor, "λ"))
}

func shortenPath(p, home string) string { //home -> ~
	if home != "" {
		if p == home {
			return "~"
		}

		if strings.HasPrefix(p, home+"/") {
			p = "~" + p[len(home):]
		}
	}

	parts := strings.Split(p, "/")

	if len(parts) > 5 {
		return parts[0] + "/" + parts[1] + "/.../" +
			parts[len(parts)-2] + "/" + parts[len(parts)-1]
	}

	return p
}

func (sh *Shell) goodbye(prefix string) { //"\n" for ^C
	if sh.User == noUser {
		fmt.Print(prefix + "Goodbye!\n\n")
		return
	}

	fmt.Printf("%sGoodbye %s!\n", prefix, paint(randomColor(), sh.User))
}
