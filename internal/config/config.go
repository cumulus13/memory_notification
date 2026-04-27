package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the entire configuration structure
type Config struct {
	App             AppConfig             `yaml:"app"`
	Growl           GrowlConfig           `yaml:"growl"`
	MemoryThreshold  MemoryThresholdConfig `yaml:"memory_threshold"`
	CleanupActions  CleanupActionsConfig  `yaml:"cleanup_actions"`
	Actions         ActionsConfig         `yaml:"actions"`
	Logging         LoggingConfig         `yaml:"logging"`
}

// AppConfig contains application-level settings
type AppConfig struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Debug   bool   `yaml:"debug"`
}

// GrowlConfig contains Growl notification settings
type GrowlConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	IconMode string `yaml:"icon_mode"`
	IconPath string `yaml:"icon_path"`
	Timeout  int    `yaml:"timeout"`
}

// MemoryThresholdConfig defines memory threshold monitoring settings
type MemoryThresholdConfig struct {
	Enabled            bool    `yaml:"enabled"`
	AvailableMinPercent float64 `yaml:"available_min_percent"`
	UsedMaxPercent     float64 `yaml:"used_max_percent"`
	CheckInterval      int     `yaml:"check_interval"`
	MaxRetries         int     `yaml:"max_retries"`
	RetryDelay         int     `yaml:"retry_delay"`
}

// CleanupActionsConfig defines cleanup commands
type CleanupActionsConfig struct {
	Commands []string `yaml:"commands"`
}

// ActionsConfig defines conditional actions based on memory state
type ActionsConfig struct {
	OnMemoryCritical *ActionConfig `yaml:"on_memory_critical"`
	OnMemoryLow      *ActionConfig `yaml:"on_memory_low"`
	OnMemoryOk       *ActionConfig `yaml:"on_memory_ok"`
}

// ActionConfig defines an action to take based on memory conditions
type ActionConfig struct {
	AvailableBelow float64            `yaml:"available_below"`
	AvailableAbove float64            `yaml:"available_above"`
	Commands       []string           `yaml:"commands"`
	Notification   NotificationConfig `yaml:"notification"`
}

// NotificationConfig defines notification settings for actions
type NotificationConfig struct {
	Title    string `yaml:"title"`
	Priority int    `yaml:"priority"`
	Sticky   bool   `yaml:"sticky"`
}

// LoggingConfig defines logging settings
type LoggingConfig struct {
	File       string `yaml:"file"`
	Level      string `yaml:"level"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(filename string) (*Config, error) {
	cfg := &Config{
		App: AppConfig{
			Name:    "Memory Notifier",
			Version: "2.0.0",
			Debug:   false,
		},
		Growl: GrowlConfig{
			Host:     "localhost",
			Port:     23053,
			IconMode: "binary",
			IconPath: "",
			Timeout:  10,
		},
		MemoryThreshold: MemoryThresholdConfig{
			Enabled:            false,
			AvailableMinPercent: 20,
			UsedMaxPercent:     80,
			CheckInterval:      0,
			MaxRetries:         3,
			RetryDelay:         30,
		},
		CleanupActions: CleanupActionsConfig{
			Commands: []string{"cleanmem.exe"},
		},
		Logging: LoggingConfig{
			File:       "memory_notifier.log",
			Level:      "info",
			MaxSize:    10,
			MaxBackups: 5,
		},
	}

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		// Create default config if it doesn't exist
		if err := createDefaultConfig(filename, cfg); err != nil {
			return nil, fmt.Errorf("failed to create default config: %w", err)
		}
		return cfg, nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return cfg, nil
}

func createDefaultConfig(filename string, cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}