package apollo

// ServiceOption is a functional option for configuring services
type ServiceOption func(*ServiceConfig)

// ServiceConfig contains configuration options for services
type ServiceConfig struct {
	// CLIPath is the path to the apollo-cli binary
	// If empty, defaults to "apollo-cli" (uses PATH)
	CLIPath string

	// ConfigPath is the path to the apollo-cli config file
	// If empty, defaults to ~/.apollo-cli/config.json
	ConfigPath string
}

// WithCLIPath sets the path to the apollo-cli binary
func WithCLIPath(path string) ServiceOption {
	return func(cfg *ServiceConfig) {
		cfg.CLIPath = path
	}
}

// WithConfigPath sets the path to the apollo-cli config file
func WithConfigPath(path string) ServiceOption {
	return func(cfg *ServiceConfig) {
		cfg.ConfigPath = path
	}
}

// applyServiceOptions applies service options and returns the config
func applyServiceOptions(opts []ServiceOption) *ServiceConfig {
	cfg := &ServiceConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}
