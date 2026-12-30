package parser

/*
	PIPES: history | wc -> "history ", "| wc"
*/

func SplitPipe(step string) (command, pipe string) { //pipe "" = there isn't one
	i := pipeStart(step)

	if i > 1 && i < len(step) && step[i] == '>' && isDigit(step[i-1]) && isSpace(step[i-2]) { //2> file
		i--
	}

	return step[:i], step[i:]
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t'
}
