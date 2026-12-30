package shell

import (
	"fmt"
	"os"

	"quercus/Source/color"
)

/*
	MESSAGES
*/

func (sh *Shell) PrintError(err error) { //something failed
	sh.Status = 1
	fmt.Fprintf(os.Stderr, "%s: %q\n", color.Paint(color.RED, "Error"), err)
}

func (sh *Shell) PrintErrorText(msg string) {
	sh.Status = 1
	fmt.Fprintf(os.Stderr, "%s: %s\n", color.Paint(color.RED, "Error"), msg)
}

func (sh *Shell) PrintUsage(cmd, msg string) { //the command was typed wrong
	sh.Status = 1
	fmt.Fprintf(os.Stderr, "%s: %s\n", color.Paint(color.YELLOW, cmd), msg)
}
