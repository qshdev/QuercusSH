package shell

import (
	"bytes"
	"os"
	"strconv"
	"strings"

	"quercus/Source/system"
)

/*
	VARIABLES: $NAME $? $(command)
*/

func (sh *Shell) valueOf(name string) string {
	switch name {
	case "?":
		return strconv.Itoa(sh.Status)
	case "$":
		return strconv.Itoa(os.Getpid())
	case "PWD": //where *.txt looks, it must be the real one
		wd, _ := os.Getwd()
		return wd
	case "HOME":
		return system.HomeDir()
	}
	return os.Getenv(name)
}

func (sh *Shell) capture(command string) string { //get the output
	var out bytes.Buffer
	cmd := system.Command(command)
	cmd.Stdout = &out
	_ = sh.runQuiet(cmd)
	return strings.TrimRight(out.String(), "\r\n")
}
