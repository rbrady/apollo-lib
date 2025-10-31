package apollo

import (
	"context"

	"github.com/grafana/apollo-lib/internal/infrastructure/cli"
	"github.com/grafana/apollo-lib/internal/infrastructure/config"
	"github.com/grafana/apollo-lib/internal/ports"
	"github.com/grafana/apollo-lib/pkg/errors"
)

// ConfigureService manages Apollo CLI configuration
type ConfigureService struct {
	cli    ports.CLIExecutor
	config ports.ConfigReader
}

// NewConfigureService creates a new configure service.
// The service does its own wiring - infrastructure is hidden from the user.
func NewConfigureService(opts ...ServiceOption) *ConfigureService {
	cfg := applyServiceOptions(opts)

	// Service wires up its own infrastructure
	cliExecutor := cli.NewExecutor(cfg.CLIPath)
	configReader := config.NewReader(cfg.ConfigPath)

	return &ConfigureService{
		cli:    cliExecutor,
		config: configReader,
	}
}

// ConfigureRequest contains the configuration parameters
type ConfigureRequest struct {
	ApolloURL     string
	ClientID      string
	ClientSecret  string
	Token         string
	TokenProvider string
}

// Configure sets up the Apollo CLI configuration
func (s *ConfigureService) Configure(ctx context.Context, req ConfigureRequest) error {
	// Validate input
	if req.ApolloURL == "" {
		return errors.NewValidationError("ApolloURL", "apollo URL is required")
	}

	// Validate authentication - need either token or client credentials
	hasToken := req.Token != ""
	hasClientCreds := req.ClientID != "" && req.ClientSecret != ""

	if !hasToken && !hasClientCreds {
		return errors.NewValidationError("authentication", "either token or client credentials (ID and secret) required")
	}

	// Run configure command with the provided credentials
	args := []string{"configure"}
	opts := []ports.ExecuteOption{
		ports.WithApolloURL(req.ApolloURL),
	}

	if req.Token != "" {
		opts = append(opts, ports.WithToken(req.Token))
	}
	if req.ClientID != "" {
		opts = append(opts, ports.WithClientID(req.ClientID))
	}
	if req.ClientSecret != "" {
		opts = append(opts, ports.WithClientSecret(req.ClientSecret))
	}
	if req.TokenProvider != "" {
		opts = append(opts, ports.WithTokenProvider(req.TokenProvider))
	}

	_, err := s.cli.Execute(ctx, args, opts...)
	if err != nil {
		return err
	}

	// Also save to our config file for later retrieval
	configData := &ports.Config{
		ApolloURL:     req.ApolloURL,
		ClientID:      req.ClientID,
		ClientSecret:  req.ClientSecret,
		Token:         req.Token,
		TokenProvider: req.TokenProvider,
	}

	return s.config.WriteConfig(ctx, configData)
}

// GetConfig retrieves the current Apollo CLI configuration
func (s *ConfigureService) GetConfig(ctx context.Context) (*Config, error) {
	return s.config.ReadConfig(ctx)
}

// UpdateURL updates only the Apollo URL in the configuration
func (s *ConfigureService) UpdateURL(ctx context.Context, url string) error {
	if url == "" {
		return errors.NewValidationError("url", "URL cannot be empty")
	}

	configData, err := s.config.ReadConfig(ctx)
	if err != nil {
		return err
	}

	configData.ApolloURL = url
	return s.config.WriteConfig(ctx, configData)
}

// UpdateToken updates only the authentication token in the configuration
func (s *ConfigureService) UpdateToken(ctx context.Context, token string) error {
	if token == "" {
		return errors.NewValidationError("token", "token cannot be empty")
	}

	configData, err := s.config.ReadConfig(ctx)
	if err != nil {
		return err
	}

	configData.Token = token
	// Clear client credentials when using static token
	configData.ClientID = ""
	configData.ClientSecret = ""
	configData.TokenProvider = "static"

	return s.config.WriteConfig(ctx, configData)
}

// UpdateClientCredentials updates the client ID and secret in the configuration
func (s *ConfigureService) UpdateClientCredentials(ctx context.Context, clientID, clientSecret string) error {
	if clientID == "" {
		return errors.NewValidationError("clientID", "client ID cannot be empty")
	}
	if clientSecret == "" {
		return errors.NewValidationError("clientSecret", "client secret cannot be empty")
	}

	configData, err := s.config.ReadConfig(ctx)
	if err != nil {
		return err
	}

	configData.ClientID = clientID
	configData.ClientSecret = clientSecret
	// Clear token when using client credentials
	configData.Token = ""
	configData.TokenProvider = "service-user"

	return s.config.WriteConfig(ctx, configData)
}
