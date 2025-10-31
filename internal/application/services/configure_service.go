package services

import (
	"context"

	"github.com/grafana/apollo-lib/internal/ports"
	"github.com/grafana/apollo-lib/pkg/errors"
)

// ConfigureService manages Apollo CLI configuration
type ConfigureService struct {
	CLI    ports.CLIExecutor
	Config ports.ConfigReader
}

// NewConfigureService creates a new configure service
func NewConfigureService(cli ports.CLIExecutor, config ports.ConfigReader) *ConfigureService {
	return &ConfigureService{
		CLI:    cli,
		Config: config,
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

	_, err := s.CLI.Execute(ctx, args, opts...)
	if err != nil {
		return err
	}

	// Also save to our config file for later retrieval
	config := &ports.Config{
		ApolloURL:     req.ApolloURL,
		ClientID:      req.ClientID,
		ClientSecret:  req.ClientSecret,
		Token:         req.Token,
		TokenProvider: req.TokenProvider,
	}

	return s.Config.WriteConfig(ctx, config)
}

// GetConfig retrieves the current Apollo CLI configuration
func (s *ConfigureService) GetConfig(ctx context.Context) (*ports.Config, error) {
	return s.Config.ReadConfig(ctx)
}

// UpdateURL updates only the Apollo URL in the configuration
func (s *ConfigureService) UpdateURL(ctx context.Context, url string) error {
	if url == "" {
		return errors.NewValidationError("url", "URL cannot be empty")
	}

	config, err := s.Config.ReadConfig(ctx)
	if err != nil {
		return err
	}

	config.ApolloURL = url
	return s.Config.WriteConfig(ctx, config)
}

// UpdateToken updates only the authentication token in the configuration
func (s *ConfigureService) UpdateToken(ctx context.Context, token string) error {
	if token == "" {
		return errors.NewValidationError("token", "token cannot be empty")
	}

	config, err := s.Config.ReadConfig(ctx)
	if err != nil {
		return err
	}

	config.Token = token
	// Clear client credentials when using static token
	config.ClientID = ""
	config.ClientSecret = ""
	config.TokenProvider = "static"

	return s.Config.WriteConfig(ctx, config)
}

// UpdateClientCredentials updates the client ID and secret in the configuration
func (s *ConfigureService) UpdateClientCredentials(ctx context.Context, clientID, clientSecret string) error {
	if clientID == "" {
		return errors.NewValidationError("clientID", "client ID cannot be empty")
	}
	if clientSecret == "" {
		return errors.NewValidationError("clientSecret", "client secret cannot be empty")
	}

	config, err := s.Config.ReadConfig(ctx)
	if err != nil {
		return err
	}

	config.ClientID = clientID
	config.ClientSecret = clientSecret
	// Clear token when using client credentials
	config.Token = ""
	config.TokenProvider = "service-user"

	return s.Config.WriteConfig(ctx, config)
}
