package services

import (
	"context"
	"encoding/json"

	"github.com/grafana/apollo-lib/internal/domain/environment"
	"github.com/grafana/apollo-lib/internal/ports"
	"github.com/grafana/apollo-lib/pkg/errors"
)

// EnvironmentService manages Apollo Environments
type EnvironmentService struct {
	CLI    ports.CLIExecutor
	Config ports.ConfigReader
}

// NewEnvironmentService creates a new environment service
func NewEnvironmentService(cli ports.CLIExecutor, config ports.ConfigReader) *EnvironmentService {
	return &EnvironmentService{
		CLI:    cli,
		Config: config,
	}
}

// ListEnvironments lists all environments in a space
func (s *EnvironmentService) ListEnvironments(ctx context.Context, spaceID string, opts ...ports.ExecuteOption) ([]environment.Environment, error) {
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

	output, err := s.CLI.Execute(ctx, args, allOpts...)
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
func (s *EnvironmentService) GetEnvironment(ctx context.Context, envID string, opts ...ports.ExecuteOption) (*environment.Environment, error) {
	if envID == "" {
		return nil, errors.NewValidationError("envID", "environment ID is required")
	}

	args := []string{"environment", "get", envID}

	allOpts := []ports.ExecuteOption{
		ports.WithOutput("json"),
	}
	allOpts = append(allOpts, opts...)

	output, err := s.CLI.Execute(ctx, args, allOpts...)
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
func (s *EnvironmentService) CreateEnvironment(ctx context.Context, req environment.CreateEnvironmentRequest, opts ...ports.ExecuteOption) (*environment.Environment, error) {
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

	output, err := s.CLI.Execute(ctx, args, allOpts...)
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
func (s *EnvironmentService) DeleteEnvironment(ctx context.Context, envID string, opts ...ports.ExecuteOption) error {
	if envID == "" {
		return errors.NewValidationError("envID", "environment ID is required")
	}

	args := []string{"environment", "delete", envID}

	allOpts := []ports.ExecuteOption{
		ports.WithOutput("json"),
	}
	allOpts = append(allOpts, opts...)

	_, err := s.CLI.Execute(ctx, args, allOpts...)
	return err
}
