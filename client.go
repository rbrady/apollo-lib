package apollo

import (
	"github.com/grafana/apollo-lib/internal/application/services"
	"github.com/grafana/apollo-lib/internal/infrastructure/cli"
	"github.com/grafana/apollo-lib/internal/infrastructure/config"
)

// Client is the main entrypoint for the Apollo library
type Client struct {
	Version     *services.VersionService
	Configure   *services.ConfigureService
	Environment *services.EnvironmentService
}

// ClientOption is a functional option for configuring the Client
type ClientOption func(*ClientConfig)

// ClientConfig contains configuration for the Apollo client
type ClientConfig struct {
	// CLIPath is the path to the apollo-cli binary
	// If empty, defaults to "apollo-cli" (uses PATH)
	CLIPath string

	// ConfigPath is the path to the apollo-cli config file
	// If empty, defaults to ~/.apollo-cli/config.json
	ConfigPath string
}

// NewClient creates a new Apollo client with the given options
func NewClient(opts ...ClientOption) *Client {
	cfg := &ClientConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	// Initialize infrastructure adapters (hidden from user)
	cliExecutor := cli.NewExecutor(cfg.CLIPath)
	configReader := config.NewReader(cfg.ConfigPath)

	// Initialize services
	return &Client{
		Version:     services.NewVersionService(cliExecutor),
		Configure:   services.NewConfigureService(cliExecutor, configReader),
		Environment: services.NewEnvironmentService(cliExecutor, configReader),
	}
}

// WithCLIPath sets the path to the apollo-cli binary
func WithCLIPath(path string) ClientOption {
	return func(cfg *ClientConfig) {
		cfg.CLIPath = path
	}
}

// WithConfigPath sets the path to the apollo-cli config file
func WithConfigPath(path string) ClientOption {
	return func(cfg *ClientConfig) {
		cfg.ConfigPath = path
	}
}
