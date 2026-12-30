package terminal

import (
	"io"
	"strings"
	"unicode/utf8"
)

/*
	KEYS: if it isn't here, it does nothing
*/

const esc = '\x1b'

var allowedKeys = map[string]string{
	"\x1b[A": "\x1b[A", "\x1bOA": "\x1b[A", //up
	"\x1b[B": "\x1b[B", "\x1bOB": "\x1b[B", //down
	"\x1b[C": "\x1b[C", "\x1bOC": "\x1b[C", //right
	"\x1b[D": "\x1b[D", "\x1bOD": "\x1b[D", //left

	"\r": "\r", "\n": "\r", //enter
	"\x7f": "\x7f", "\b": "\x7f", //backspace
	"\x03": "\x05\x15\r", //^C: clean the line
	"\x04": "\x04",       //^D
}

type keyReader struct {
	in          io.Reader
	pending     string
	interrupted bool //^C
}

func (k *keyReader) Read(p []byte) (int, error) {
	for k.pending == "" {
		buf := make([]byte, 256)
		n, err := k.in.Read(buf)
		if n == 0 {
			return 0, err
		}

		typed := string(buf[:n])
		if strings.Contains(typed, "\x03") {
			k.interrupted = true
		}
		k.pending = cleanKeys(typed)
	}

	n := copy(p, k.pending)
	k.pending = k.pending[n:]
	return n, nil
}

func cleanKeys(typed string) string { //remove special keys
	typed = strings.ReplaceAll(typed, "\r\n", "\r")
	clean := ""

	for typed != "" {
		size := keySize(typed)
		key := typed[:size]
		typed = typed[size:]

		if size == 1 && key[0] >= ' ' && key != "\x7f" {
			clean += key //normal letter
		} else {
			clean += allowedKeys[key]
		}
	}

	return clean
}

func keySize(s string) int { //bytes of the first key
	if s[0] != esc || len(s) == 1 || s[1] == esc {
		return 1
	}

	switch s[1] {
	case 'O': //F1, F2 ...
		return min(3, len(s))

	case '[': //arrows, delete, home ...
		for i := 2; i < len(s); i++ {
			first := i == 2 && s[i] == '['
			if s[i] >= '@' && s[i] <= '~' && !first {
				return i + 1
			}
		}
		return len(s)
	}

	_, size := utf8.DecodeRuneInString(s[1:]) //alt + letter
	return 1 + size
}
