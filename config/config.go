package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	ProjectName string `mapstructure:"project"`
	ImageTag    string `mapstructure:"image-tag"`
	Dockerfile  string `mapstructure:"dockerfile"`
	ComposeFile string `mapstructure:"compose-file"`
	DryRun      bool   `mapstructure:"dry-run"`
	Force       bool   `mapstructure:"force"`
	Verbose     bool   `mapstructure:"verbose"`
}

func LoadConfig(cfgFile string) (*viper.Viper, error) {
	v := viper.New()

	v.SetConfigName("dockwarden")
	v.SetConfigType("yaml")

	configPaths := []string{
		".",
		"./config",
		filepath.Join(os.Getenv("HOME"), ".config", "dockwarden"),
		"/etc/dockwarden",
	}

	for _, p := range configPaths {
		v.AddConfigPath(p)
	}

	if cfgFile != "" {
		v.SetConfigFile(cfgFile)
	}

	v.SetEnvPrefix("DW")
	v.AutomaticEnv()

	v.SetDefault("project", "")
	v.SetDefault("image-tag", "latest")
	v.SetDefault("dockerfile", "Dockerfile")
	v.SetDefault("compose-file", "docker-compose.yml")
	v.SetDefault("dry-run", false)
	v.SetDefault("force", false)
	v.SetDefault("verbose", false)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	return v, nil
}

func ParseConfig(v *viper.Viper) (*Config, error) {
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode config: %w", err)
	}
	return &cfg, nil
}
