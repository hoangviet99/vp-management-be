package config

import (
	"fmt"
	"github.com/spf13/viper"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Config holds all configuration
type Config struct {
	Database struct {
		Host          string `mapstructure:"host" yaml:"host"`
		Port          string `mapstructure:"port" yaml:"port"`
		Username      string `mapstructure:"username" yaml:"username"`
		Password      string `mapstructure:"password" yaml:"password"`
		Name          string `mapstructure:"name" yaml:"name"`
		Ssl           bool   `mapstructure:"ssl" yaml:"ssl"`
		McframeDb     string `mapstructure:"mcframe_db" yaml:"mcframe_db"`
		McframeSchema string `mapstructure:"mcframe_schema" yaml:"mcframe_schema"`
	} `mapstructure:"database" yaml:"database"`
	Server struct {
		Port     string `mapstructure:"port" yaml:"port"`
		GRPCPort string `mapstructure:"grpc_port" yaml:"grpc_port"`
	} `mapstructure:"server" yaml:"server"`
}

var config Config

// LoadConfig reads configuration from file or environment variables
func LoadConfig() (*Config, error) {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	// Get the absolute path to the config directory
	configPath, err := filepath.Abs("./config")
	if err != nil {
		return nil, fmt.Errorf("error getting config path: %v", err)
	}

	viper.SetConfigType("yaml")
	viper.SetConfigName(env)
	viper.AddConfigPath(configPath)

	//// Enable environment variables
	viper.AutomaticEnv()

	// Replace ENV
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Try to read the config file
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Error reading config file: %v", err)
		return nil, err
	}

	// Set defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5432")
	viper.SetDefault("database.username", "postgres")
	viper.SetDefault("database.db_name", "postgres")
	viper.SetDefault("server.port", "8080")

	err = viper.Unmarshal(&config)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %v", err)
	}

	return &config, nil
}

// GetConfig returns the current configuration
func GetConfig() *Config {
	return &config
}
