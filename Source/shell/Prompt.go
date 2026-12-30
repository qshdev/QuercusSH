package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"quercus/Source/color"
)

func (sh *Shell) prompt() string {
	path := "Unknown"
	if wd, err := os.Getwd(); err == nil {
		home, _ := os.UserHomeDir()
		path = shortenPath(filepath.ToSlash(wd), filepath.ToSlash(home))
	}

	who := color.Paint(sh.userColor, sh.Hostname)
	if sh.User != NoUser {
		who = color.Paint(sh.userColor, sh.User) + "@" + who
	}

	status := ""
	if sh.Status != 0 { //the last command failed
		status = color.Paint(color.RED, strconv.Itoa(sh.Status)) + " "
	}

	return fmt.Sprintf("%s [%s] %s%s ", who, color.Paint(sh.pathColor, path), status, color.Paint(sh.inputColor, "λ"))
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
	if sh.User == NoUser {
		fmt.Print(prefix + "Goodbye!\n\n")
		return
	}

	fmt.Printf("%sGoodbye %s!\n", prefix, color.Paint(color.Random(), sh.User))
}
