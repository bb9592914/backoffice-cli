package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configDir = ".mycli"
const credentialsFile = "credentials.json"

type Credentials struct {
	Token   string   `json:"token"`
	Email   string   `json:"email"`
	Name    string   `json:"name"`
	UserID  int      `json:"user_id"`
	BrandID int      `json:"brand_id"`
	Roles   []string `json:"roles"`
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home directory not found: %w", err)
	}
	return filepath.Join(home, configDir), nil
}

func SaveCredentials(creds Credentials) error {
	dir, err := configPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	data, err := json.Marshal(creds)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return os.WriteFile(filepath.Join(dir, credentialsFile), data, 0600)
}

func LoadCredentials() (*Credentials, error) {
	dir, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(filepath.Join(dir, credentialsFile))
	if err != nil {
		return nil, fmt.Errorf("credentials file not found: %w", err)
	}

	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, fmt.Errorf("failed to parse credentials file: %w", err)
	}

	return &creds, nil
}

func ClearCredentials() error {
	dir, err := configPath()
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(dir, credentialsFile))
}
