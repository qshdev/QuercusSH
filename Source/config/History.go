package config

import (
	"errors"
	"os"
	"strings"
)

/*
	HISTORY
*/

func CreateHistory(path string) error {
	return createIfMissing(path, nil, 0600)
}

func AddHistory(path, line string) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)

	if err != nil {
		return //shh
	}

	defer f.Close()
	_, _ = f.WriteString(line + "\n")
}

func ReadHistory(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	isEnd := func(c rune) bool { return c == '\n' }
	return strings.FieldsFunc(string(data), isEnd), nil
}

func ClearHistory(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return os.WriteFile(path, nil, 0600)
}
