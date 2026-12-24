package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	appName    = "namectl"
	configFile = "config.yaml"
)

// Config holds the CLI configuration.
type Config struct {
	Username      string `yaml:"username" mapstructure:"username"`
	APIToken      string `yaml:"api_token" mapstructure:"api_token"`
	Server        string `yaml:"server" mapstructure:"server"`
	DefaultOutput string `yaml:"default_output" mapstructure:"default_output"`
}

// Dir returns the config directory path, creating it if needed.
func Dir() (string, error) {
	if env := os.Getenv("NAMECTL_CONFIG_DIR"); env != "" {
		return env, nil
	}
	home, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("config dir: %w", err)
	}
	return filepath.Join(home, appName), nil
}

// FilePath returns the full path to the config file.
func FilePath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFile), nil
}

// Load reads the config from file and env var overrides.
func Load(configPath string) (*Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")

	// Defaults
	v.SetDefault("server", "")
	v.SetDefault("default_output", "")

	// Env var overrides (highest priority)
	v.SetEnvPrefix("")
	_ = v.BindEnv("username", "NAMECOM_USERNAME")
	_ = v.BindEnv("api_token", "NAMECOM_API_TOKEN")
	_ = v.BindEnv("server", "NAMECOM_SITE")
	_ = v.BindEnv("default_output", "NAMECTL_OUTPUT")

	// Load from file
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		dir, err := Dir()
		if err != nil {
			return nil, err
		}
		v.AddConfigPath(dir)
		v.SetConfigName("config")
	}

	if err := v.ReadInConfig(); err != nil {
		// Config file not found is OK — env vars might provide everything
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("read config: %w", err)
			}
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &cfg, nil
}

// Save writes the config to disk with secure permissions.
func Save(cfg *Config) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	fp := filepath.Join(dir, configFile)
	content := fmt.Sprintf("username: %q\napi_token: %q\nserver: %q\ndefault_output: %q\n",
		cfg.Username, cfg.APIToken, cfg.Server, cfg.DefaultOutput)

	if err := os.WriteFile(fp, []byte(content), 0600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// Remove deletes stored credentials from the config file.
func Remove() error {
	fp, err := FilePath()
	if err != nil {
		return err
	}
	if err := os.Remove(fp); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove config: %w", err)
	}
	return nil
}
