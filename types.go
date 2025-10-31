package apollo

import (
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

// Config types
type (
	Config = ports.Config
)

// Execute options (re-export from ports for user convenience)
type (
	ExecuteOption  = ports.ExecuteOption
	ExecuteOptions = ports.ExecuteOptions
)

// Expose execute option builders for per-call configuration overrides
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
