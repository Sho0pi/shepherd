package config

import (
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	MaxWorkers int
	MaxIssues  int
}

// Load resolves config with precedence: env > $repo/.shepherd/config > defaults.
// The config file is dotenv-style KEY=VALUE, compatible with the legacy bash version.
func Load(repo string) Config {
	v := viper.New()
	v.SetDefault("MAX_WORKERS", 2)
	v.SetDefault("MAX_ISSUES", 5)
	v.SetConfigFile(filepath.Join(repo, ".shepherd", "config"))
	v.SetConfigType("env")
	_ = v.ReadInConfig() // missing file is fine
	v.AutomaticEnv()     // env beats config file in viper's precedence order
	return Config{
		MaxWorkers: v.GetInt("MAX_WORKERS"),
		MaxIssues:  v.GetInt("MAX_ISSUES"),
	}
}
