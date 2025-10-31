package apollo

import (
	"github.com/grafana/apollo-lib/internal/application/services"
	"github.com/grafana/apollo-lib/internal/domain/environment"
	"github.com/grafana/apollo-lib/internal/ports"
)

// Re-export common types that users need

// Environment types
type (
	Environment              = environment.Environment
	CreateEnvironmentRequest = environment.CreateEnvironmentRequest
	UpdateEnvironmentRequest = environment.UpdateEnvironmentRequest
	EnvironmentFilters       = environment.EnvironmentFilters
)

// Service types
type (
	VersionInfo      = services.VersionInfo
	ConfigureRequest = services.ConfigureRequest
)

// Config types
type (
	Config = ports.Config
)

// Execute options (re-export from ports for user convenience)
type (
	ExecuteOption  = ports.ExecuteOption
	ExecuteOptions = ports.ExecuteOptions
)

// Expose option builders
var (
	WithApolloURL          = ports.WithApolloURL
	WithToken              = ports.WithToken
	WithClientID           = ports.WithClientID
	WithClientSecret       = ports.WithClientSecret
	WithTokenProvider      = ports.WithTokenProvider
	WithEnvironment        = ports.WithEnvironment
	WithSpaceID            = ports.WithSpaceID
	WithOutput             = ports.WithOutput
	WithDebug              = ports.WithDebug
	WithInsecureSkipVerify = ports.WithInsecureSkipVerify
	WithHTTPTimeout        = ports.WithHTTPTimeout
	WithQuiet              = ports.WithQuiet
)
