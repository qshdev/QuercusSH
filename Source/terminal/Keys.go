package terminal

import (
	"io"
	"strings"
	"unicode/utf8"
)

/*
	KEYS
*/

const (
	keyUp        = "\x1b[A"
	keyDown      = "\x1b[B"
	keyRight     = "\x1b[C"
	keyLeft      = "\x1b[D"
	keyHome      = "\x1b[H" //fn & left
	keyEnd       = "\x1b[F" //fn & right
	keyEnter     = "\r"
	keyTab       = "\t"
	keyBackspace = "\x7f"
	keyStop      = "\x03" //stop
	keyClose     = "\x04" //close

	cleanLine = "\x05\x15\r"
	tabSpaces = "    "
)

var sameKey = map[string]string{
	"\x1bOA": keyUp, "\x1bOB": keyDown, "\x1bOC": keyRight, "\x1bOD": keyLeft,
	"\x1bOH": keyHome, "\x1b[1~": keyHome, "\x1b[7~": keyHome,
	"\x1bOF": keyEnd, "\x1b[4~": keyEnd, "\x1b[8~": keyEnd,
	"\n": keyEnter, "\r\n": keyEnter, "\b": keyBackspace,
}

type keyReader struct {
	in          io.Reader
	typed       string
	interrupted bool
}

func (k *keyReader) next() (string, error) {
	for {
		if k.typed == "" {
			buf := make([]byte, 256)
			n, err := k.in.Read(buf)
			if n == 0 {
				return "", err
			}
			k.typed = string(buf[:n])
		}

		size := keySize(k.typed)
		key := k.typed[:size]
		k.typed = k.typed[size:]

		if same, ok := sameKey[key]; ok {
			key = same
		}
		if key == keyTab && k.typed != "" && k.typed[0] > ' ' && k.typed[0] != keyBackspace[0] { //pasted
			key = tabSpaces
		}
		if isAllowed(key) {
			return key, nil
		}
	}
}

func (k *keyReader) giveBack(key string) {
	k.typed = key + k.typed
}

func (k *keyReader) Read(p []byte) (int, error) {
	key, err := k.next()
	if err != nil {
		return 0, err
	}

	if key == keyStop {
		k.interrupted = true
		key = cleanLine
	}
	return copy(p, key), nil
}

func isAllowed(key string) bool {
	switch key {
	case keyUp, keyDown, keyRight, keyLeft, keyHome, keyEnd, keyEnter, keyTab, keyBackspace, keyStop, keyClose:
		return true
	}
	return key[0] >= ' '
}

func keySize(s string) int {
	if strings.HasPrefix(s, "\r\n") {
		return 2
	}
	if s[0] != '\x1b' {
		_, size := utf8.DecodeRuneInString(s)
		return size
	}
	if len(s) == 1 || s[1] == '\x1b' {
		return 1
	}

	switch s[1] {
	case 'O': //function keys
		return min(3, len(s))

	case '[': //arrows
		for i := 2; i < len(s); i++ {
			first := i == 2 && s[i] == '['
			if s[i] >= '@' && s[i] <= '~' && !first {
				return i + 1
			}
		}
		return len(s)
	}

	_, size := utf8.DecodeRuneInString(s[1:]) //alt & a letter
	return 1 + size
}
