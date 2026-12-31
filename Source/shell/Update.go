package shell

import (
	"fmt"
	"os"
	"os/exec"

	"golang.org/x/mod/semver"

	"quercus/Source/color"
	"quercus/Source/config"
	"quercus/Source/system"
)

/*
	UPDATE
*/

func (sh *Shell) findUpdate() { //without making you wait
	if sh.editor == nil || config.CheckedToday(sh.ConfigPath) {
		return
	}
	go func() { sh.latest <- system.LatestVersion() }()
}

func (sh *Shell) offerUpdate() {
	select {
	case latest := <-sh.latest:
		if semver.IsValid(latest) {
			config.SaveCheck(sh.ConfigPath)
			sh.update("v"+sh.Version, latest)
		}
	default: //still looking
	}
}

func (sh *Shell) update(version, latest string) {
	if semver.Compare(latest, version) <= 0 {
		return
	}

	question := fmt.Sprintf("%s qsh version available: %s update? y|n: ", color.Paint(color.GREEN, "new"), latest)
	if !sh.Ask(question, "\npass\n") {
		return
	}

	path, err := updatePath()
	if err == nil {
		err = system.Update(latest, path)
	}
	if err != nil {
		sh.PrintWarn(err.Error())
		return
	}
	fmt.Printf("%s: qsh %s changed to %s, open it again to use it\n", color.Paint(color.GREEN, "Done"), version, latest)
}

func updatePath() (string, error) { //the one you use
	exe, err := os.Executable()
	inPath, _ := exec.LookPath("qsh")
	if err == nil && exe == inPath {
		return exe, nil
	}
	return system.InstalledPath()
}
