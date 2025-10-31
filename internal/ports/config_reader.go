package ports

import "context"

// Config represents Apollo CLI configuration
type Config struct {
	ApolloURL     string
	ClientID      string
	ClientSecret  string
	Token         string
	TokenProvider string
}

// ConfigReader defines the interface for reading Apollo CLI configuration
type ConfigReader interface {
	// ReadConfig reads the Apollo CLI configuration
	ReadConfig(ctx context.Context) (*Config, error)

	// WriteConfig writes the Apollo CLI configuration
	WriteConfig(ctx context.Context, config *Config) error
}
