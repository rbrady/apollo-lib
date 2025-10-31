package config

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/grafana/apollo-lib/internal/ports"
)

// Reader is a concrete implementation of ports.ConfigReader
type Reader struct {
	// ConfigPath is the path to the apollo-cli config file
	// If empty, defaults to ~/.apollo-cli/config.json
	ConfigPath string
}

// NewReader creates a new config reader
func NewReader(configPath string) *Reader {
	if configPath == "" {
		home, _ := os.UserHomeDir()
		configPath = filepath.Join(home, ".apollo-cli", "config.json")
	}
	return &Reader{
		ConfigPath: configPath,
	}
}

// configFile represents the structure of the apollo-cli config file
type configFile struct {
	ApolloURL     string `json:"apollo_url,omitempty"`
	ClientID      string `json:"client_id,omitempty"`
	ClientSecret  string `json:"client_secret,omitempty"`
	Token         string `json:"token,omitempty"`
	TokenProvider string `json:"token_provider,omitempty"`
}

// ReadConfig reads the Apollo CLI configuration from file
func (r *Reader) ReadConfig(ctx context.Context) (*ports.Config, error) {
	data, err := os.ReadFile(r.ConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return empty config if file doesn't exist
			return &ports.Config{}, nil
		}
		return nil, err
	}

	var cf configFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return nil, err
	}

	return &ports.Config{
		ApolloURL:     cf.ApolloURL,
		ClientID:      cf.ClientID,
		ClientSecret:  cf.ClientSecret,
		Token:         cf.Token,
		TokenProvider: cf.TokenProvider,
	}, nil
}

// WriteConfig writes the Apollo CLI configuration to file
func (r *Reader) WriteConfig(ctx context.Context, config *ports.Config) error {
	cf := configFile{
		ApolloURL:     config.ApolloURL,
		ClientID:      config.ClientID,
		ClientSecret:  config.ClientSecret,
		Token:         config.Token,
		TokenProvider: config.TokenProvider,
	}

	data, err := json.MarshalIndent(cf, "", "  ")
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(r.ConfigPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Write config file with restricted permissions
	return os.WriteFile(r.ConfigPath, data, 0600)
}
