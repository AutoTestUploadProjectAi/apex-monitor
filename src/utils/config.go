package utils

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
)

// Config represents the application configuration
// swagger:model Config
// @Description Configuration for the application
// @Required
// @Param Environment string "Environment of the application"
// @Param Port int "Port number of the application"
// @Param Database string "Database connection string"
// @Param LogFile string "Log file path"
// @Param LogLevel string "Log level (INFO, WARN, ERROR)"
// @Param PrimaryAccentColor string "Primary accent color"
// @Param BackgroundColor string "Background color"
// @Param TextColor string "Text color"
type Config struct {
	Environment string `json:"environment"`
	Port        int    `json:"port"`
	Database    string `json:"database"`
	LogFile     string `json:"log_file"`
	LogLevel    string `json:"log_level"`
	PrimaryAccentColor string `json:"primary_accent_color"`
	BackgroundColor string `json:"background_color"`
	TextColor string `json:"text_color"`
}

// LoadConfig loads the configuration from a file
// @Description Load the configuration from a file
// @Param filePath string "Path to the configuration file"
// @Return Config "Loaded configuration"
// @Return error "Error loading configuration"
func LoadConfig(filePath string) (Config, error) {
	config := Config{}
	
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return config, fmt.Errorf("config file %s does not exist", filePath)
	}
	
	// Read the configuration file
	configBytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		return config, fmt.Errorf("failed to read config file: %w", err)
	}
	
	// Unmarshal the configuration
	if err := json.Unmarshal(configBytes, &config); err != nil {
		return config, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	
	// Validate the configuration
	if err := validateConfig(config); err != nil {
		return config, fmt.Errorf("invalid config: %w", err)
	}
	
	return config, nil
}

// validateConfig validates the configuration
// @Description Validate the configuration
// @Param config Config "Configuration to validate"
// @Return error "Error if configuration is invalid"
func validateConfig(config Config) error {
	if config.Environment == "" {
		return fmt.Errorf("environment cannot be empty")
	}
	if config.Port < 1 || config.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	if config.Database == "" {
		return fmt.Errorf("database cannot be empty")
	}
	if config.LogFile == "" {
		return fmt.Errorf("log file cannot be empty")
	}
	if config.LogLevel != "INFO" && config.LogLevel != "WARN" && config.LogLevel != "ERROR" {
		return fmt.Errorf("log level must be one of INFO, WARN, ERROR")
	}
	if config.PrimaryAccentColor == "" {
		return fmt.Errorf("primary accent color cannot be empty")
	}
	if config.BackgroundColor == "" {
		return fmt.Errorf("background color cannot be empty")
	}
	if config.TextColor == "" {
		return fmt.Errorf("text color cannot be empty")
	}
	return nil
}

// GetConfig returns the configuration
// @Description Get the configuration
// @Return Config "Configuration"
func GetConfig() Config {
	configFile := "config/config.json"
	if file, err := filepath.Abs(configFile); err != nil {
		log.Fatal(err)
	} else {
		config, err := LoadConfig(file)
		if err != nil {
			log.Fatal(err)
		}
		return config
	}
	return Config{}
}
