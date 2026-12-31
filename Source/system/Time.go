//go:build !native || windows

package system

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

var zone = sync.OnceValue(findZone)

func LocalTime(t time.Time) time.Time {
	return t.In(zone())
}

func findZone() *time.Location { //android
	if runtime.GOOS != "android" || os.Getenv("TZ") != "" {
		return time.Local
	}

	name, err := exec.Command("getprop", "persist.sys.timezone").Output()
	if err != nil || len(name) < 2 {
		return time.Local
	}

	place, err := time.LoadLocation(strings.TrimSpace(string(name)))
	if err != nil {
		return time.Local
	}
	return place
}
