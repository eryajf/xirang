package system

import appconfig "github.com/eryajf/xirang/config"

// Config is retained while the HTTP implementation is being moved. The source
// of truth has already moved to config, so deployment configuration is not
// duplicated across the two layouts.
type Config = appconfig.Config

func LoadConfig() (Config, error) { return appconfig.Load() }
