package config

import (
	"os"
	"strings"
)

/*
	HISTORY: one command in every line
*/

func CreateHistory(path string) error {
	return createIfMissing(path, nil, 0600)
}

func AddHistory(path, line string) { //write typed command in history file
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)

	if err != nil {
		return //shh
	}

	defer f.Close()
	_, _ = f.WriteString(line + "\n")
}

func ReadHistory(path string) ([]string, error) { //no file = no history
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	content := strings.TrimRight(string(data), "\n")
	if content == "" {
		return nil, nil
	}

	return strings.Split(content, "\n"), nil
}

func ClearHistory(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}

	return os.WriteFile(path, nil, 0600)
}
