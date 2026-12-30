package shell

import (
	"bytes"
	"os"
	"strconv"
	"strings"

	"quercus/Source/parser"
	"quercus/Source/system"
)

/*
	VARIABLES: $VAR ${VAR} $? $(command)
*/

func (sh *Shell) valueOf(raw string) string {
	switch {
	case raw == "$?":
		return strconv.Itoa(sh.Status)
	case raw[0] == '`':
		return sh.capture(raw[1 : len(raw)-1])
	case strings.HasPrefix(raw, "$((") && !system.IsWindows: //math
		return sh.capture("echo " + raw)
	case strings.HasPrefix(raw, "$("):
		return sh.capture(raw[2 : len(raw)-1])
	}

	name := strings.Trim(raw[1:], "{}")
	if !parser.IsName(name) { //${VAR:-other}
		return sh.capture(`echo "` + raw + `"`)
	}

	if name == "HOME" {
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
