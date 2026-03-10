package config

import (
	"encoding/json"
	"os"
)

func (cfg *Config) SetUser(name string) error {
	// Set the current_user_name value in gatorconfig
	cfg.CurrentUser = name
	// Get the home directory path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	// Build the full file path to .gatorconfig.json
	filePath := homeDir + "/.gatorconfig.json"
	// Marshall the config back into JSON format
	dat, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	// Write the new file
	err = os.WriteFile(filePath, dat, 0644)
	if err != nil {
		return err
	}
	return nil
}
