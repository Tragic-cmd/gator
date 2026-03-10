package config

import (
	"encoding/json"
	"os"
)

func Read() (Config, error) {
	// Get the home directory path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
	// Build the full file path to .gatorconfig.json
	filePath := homeDir + "/.gatorconfig.json"
	// Open the file
	content, err := os.ReadFile(filePath)
	if err != nil {
		return Config{}, err
	}
	// Decode the JSON into a Config struct
	cfg := Config{}
	err = json.Unmarshal(content, &cfg)
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}
