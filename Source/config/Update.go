package config

import (
	"os"
	"path/filepath"
	"time"
)

/*
	UPDATE
*/

func checkPath(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "last_check")
}

func CheckedToday(configPath string) bool {
	last, err := os.ReadFile(checkPath(configPath))
	return err == nil && string(last) == today()
}

func SaveCheck(configPath string) {
	_ = os.WriteFile(checkPath(configPath), []byte(today()), 0600)
}

func today() string {
	return time.Now().Format(time.DateOnly)
}
