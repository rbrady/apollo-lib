package apollo

import (
	"context"
	"encoding/json"

	"github.com/grafana/apollo-lib/internal/domain/environment"
	"github.com/grafana/apollo-lib/internal/infrastructure/cli"
	"github.com/grafana/apollo-lib/internal/infrastructure/config"
	"github.com/grafana/apollo-lib/internal/ports"
	"github.com/grafana/apollo-lib/pkg/errors"
)

// EnvironmentService manages Apollo Environments
type EnvironmentService struct {
	cli    ports.CLIExecutor
	config ports.ConfigReader
}

// NewEnvironmentService creates a new environment service.
// The service does its own wiring - infrastructure is hidden from the user.
func NewEnvironmentService(opts ...ServiceOption) *EnvironmentService {
	cfg := applyServiceOptions(opts)

	// Service wires up its own infrastructure
	cliExecutor := cli.NewExecutor(cfg.CLIPath)
	configReader := config.NewReader(cfg.ConfigPath)

	return &EnvironmentService{
		cli:    cliExecutor,
		config: configReader,
	}
}

// ListEnvironments lists all environments in a space
func (s *EnvironmentService) ListEnvironments(ctx context.Context, spaceID string, opts ...ExecuteOption) ([]Environment, error) {
	if spaceID == "" {
		return nil, errors.NewValidationError("spaceID", "space ID is required")
	}

	args := []string{"environment", "list"}

	// Merge space ID with additional options
	allOpts := []ports.ExecuteOption{
		ports.WithSpaceID(spaceID),
		ports.WithOutput("json"),
	}
	allOpts = append(allOpts, opts...)

	output, err := s.cli.Execute(ctx, args, allOpts...)
	if err != nil {
		return nil, err
	}

	var environments []environment.Environment
	if err := json.Unmarshal(output, &environments); err != nil {
		return nil, err
	}

	return environments, nil
}

// GetEnvironment retrieves a single environment by ID
func (s *EnvironmentService) GetEnvironment(ctx context.Context, envID string, opts ...ExecuteOption) (*Environment, error) {
	if envID == "" {
		return nil, errors.NewValidationError("envID", "environment ID is required")
	}

	args := []string{"environment", "get", envID}

	allOpts := []ports.ExecuteOption{
		ports.WithOutput("json"),
	}
	allOpts = append(allOpts, opts...)

	output, err := s.cli.Execute(ctx, args, allOpts...)
	if err != nil {
		return nil, err
	}

	var env environment.Environment
	if err := json.Unmarshal(output, &env); err != nil {
		return nil, err
	}

	return &env, nil
}

// CreateEnvironment creates a new environment
func (s *EnvironmentService) CreateEnvironment(ctx context.Context, req CreateEnvironmentRequest, opts ...ExecuteOption) (*Environment, error) {
	if req.Name == "" {
		return nil, errors.NewValidationError("name", "environment name is required")
	}
	if req.SpaceID == "" {
		return nil, errors.NewValidationError("spaceID", "space ID is required")
	}

	args := []string{"environment", "create", req.Name}

	allOpts := []ports.ExecuteOption{
		ports.WithSpaceID(req.SpaceID),
		ports.WithOutput("json"),
	}
	allOpts = append(allOpts, opts...)

	output, err := s.cli.Execute(ctx, args, allOpts...)
	if err != nil {
		return nil, err
	}

	var env environment.Environment
	if err := json.Unmarshal(output, &env); err != nil {
		return nil, err
	}

	return &env, nil
}

// DeleteEnvironment deletes an environment (opens a change request)
func (s *EnvironmentService) DeleteEnvironment(ctx context.Context, envID string, opts ...ExecuteOption) error {
	if envID == "" {
		return errors.NewValidationError("envID", "environment ID is required")
	}

	args := []string{"environment", "delete", envID}

	allOpts := []ports.ExecuteOption{
		ports.WithOutput("json"),
	}
	allOpts = append(allOpts, opts...)

	_, err := s.cli.Execute(ctx, args, allOpts...)
	return err
}
