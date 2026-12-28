package main

/*
	Commands that open an editor
*/

func nano(sh *Shell, args []string) { //Nano editor
	sh.runProgram("nano", args...)
}

func nvim(sh *Shell, args []string) { //Nvim editor
	sh.runProgram(firstInstalled("nvim", "vim"), args...)
}

func editConfig(sh *Shell, _ []string) { //open json config & apply changes
	if !sh.openEditor(sh.configPath) {
		sh.printErrorText("no editor found in path.")
		return
	}

	sh.loadConfig()
}

func openHistory(sh *Shell, _ []string) { //open history file with available editor
	if !sh.openEditor(sh.historyPath) {
		sh.printErrorText("no editor found in path.")
	}
}

func openFile(sh *Shell, args []string) {
	flags, pos := splitFlags(args)

	if len(pos) == 0 {
		sh.printUsage("openfile", "not enough arguments.")
		return
	}

	var forcedFlag string

	for _, f := range flags {
		if _, ok := editorFlags[f]; !ok {
			sh.printUsage("openfile", "unknown flag.")
			return
		}

		if forcedFlag != "" && forcedFlag != f {
			sh.printUsage("openfile", "too many arguments.")
			return
		}

		forcedFlag = f
	}

	if forcedFlag != "" {
		if !sh.runEditor(editorFlags[forcedFlag], pos) {
			sh.printErrorText("editor not found in path.")
		}
		return
	}

	if !sh.openEditor(pos...) {
		sh.printErrorText("no editor found in path.")
	}
}
