package shell

import (
	"quercus/Source/color"
	"quercus/Source/config"
)

/*
	CONFIG: use what quercus.json says
*/

func (sh *Shell) createFiles() { //config & history, if missing
	if err := config.CreateConfig(sh.ConfigPath); err != nil {
		sh.PrintError(err)
	}

	if err := config.CreateHistory(sh.HistoryPath); err != nil {
		sh.PrintError(err)
	}
}

func (sh *Shell) LoadConfig() {
	cfg, ok := config.Load(sh.ConfigPath)
	if !ok {
		return
	}

	if cfg.User != "" {
		sh.User = cfg.User
	}
	if cfg.Hostname != "" {
		sh.Hostname = cfg.Hostname
	}

	sh.Aliases = cfg.Aliases

	setColor(&sh.pathColor, cfg.Pathcolor)
	setColor(&sh.userColor, cfg.Usercolor)
	setColor(&sh.inputColor, cfg.Inputcolor)
}

func setColor(dst *string, name string) { //bad name = no change
	if c, ok := color.ByName(name); ok {
		*dst = c
	}
}
