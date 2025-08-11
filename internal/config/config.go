package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	DataDir      string        `mapstructure:"data_dir"`
	DB           string        `mapstructure:"db"`
	Timezone     string        `mapstructure:"timezone"`
	Output       string        `mapstructure:"output"`
	NoColor      bool          `mapstructure:"no_color"`
	Location     *time.Location
}

var (
	cfg *Config
)

// Init initializes the configuration
func Init(configFile string) error {
	viper.SetConfigName("clitask")
	viper.SetConfigType("yaml")
	
	// Set default values
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}
	
	defaultDataDir := filepath.Join(homeDir, ".clitask")
	viper.SetDefault("data_dir", defaultDataDir)
	viper.SetDefault("db", "json")
	viper.SetDefault("timezone", "Local")
	viper.SetDefault("output", "table")
	viper.SetDefault("no_color", false)
	
	// Set config search paths
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		viper.AddConfigPath(homeDir)
		viper.AddConfigPath(".")
	}
	
	// Bind environment variables
	viper.SetEnvPrefix("CLITASK")
	viper.AutomaticEnv()
	
	// Read config file (if exists)
	if err := viper.ReadInConfig(); err != nil {
		// It's okay if config file doesn't exist
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return fmt.Errorf("failed to read config file: %w", err)
		}
	}
	
	// Unmarshal config
	cfg = &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}
	
	// Parse timezone
	if cfg.Timezone == "Local" {
		cfg.Location = time.Local
	} else {
		loc, err := time.LoadLocation(cfg.Timezone)
		if err != nil {
			return fmt.Errorf("invalid timezone %s: %w", cfg.Timezone, err)
		}
		cfg.Location = loc
	}
	
	return nil
}

// Get returns the current configuration
func Get() *Config {
	if cfg == nil {
		// Return default config if not initialized
		homeDir, _ := os.UserHomeDir()
		return &Config{
			DataDir:  filepath.Join(homeDir, ".clitask"),
			DB:       "json",
			Timezone: "Local",
			Output:   "table",
			NoColor:  false,
			Location: time.Local,
		}
	}
	return cfg
}

// Set updates a configuration value
func Set(key string, value interface{}) {
	viper.Set(key, value)
	viper.Unmarshal(cfg)
}

// SaveConfig saves the current configuration to file
func SaveConfig() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}
	
	configFile := filepath.Join(homeDir, ".clitask.yaml")
	return viper.WriteConfigAs(configFile)
}
