package shell

import (
	"quercus/Source/color"
	"quercus/Source/config"
)

/*
	CONFIG
*/

func (sh *Shell) createFiles() {
	if err := config.CreateConfig(sh.ConfigPath); err != nil {
		sh.PrintError(err)
	}

	if err := config.CreateHistory(sh.HistoryPath); err != nil {
		sh.PrintError(err)
	}
}

func (sh *Shell) LoadConfig() {
	cfg, err := config.Load(sh.ConfigPath)
	if err != nil {
		sh.PrintWarn(err.Error())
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

func setColor(dst *string, name string) {
	if c, ok := color.ByName(name); ok {
		*dst = c
	}
}
