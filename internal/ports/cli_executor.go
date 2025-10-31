package ports

import "context"

// CLIExecutor defines the interface for executing apollo-cli commands
type CLIExecutor interface {
	// Execute runs apollo-cli with the given arguments and returns the output
	Execute(ctx context.Context, args []string, opts ...ExecuteOption) ([]byte, error)
}

// ExecuteOption is a functional option for configuring CLI execution
type ExecuteOption func(*ExecuteOptions)

// ExecuteOptions contains all configuration options for CLI execution
type ExecuteOptions struct {
	ApolloURL          string
	Token              string
	ClientID           string
	ClientSecret       string
	TokenProvider      string
	Environment        string
	SpaceID            string
	Output             string // json, yaml, pretty
	Debug              bool
	InsecureSkipVerify bool
	HTTPTimeout        int
	Quiet              bool
}

// WithApolloURL sets the base URL for Apollo
func WithApolloURL(url string) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.ApolloURL = url
	}
}

// WithToken sets the Bearer token for authentication
func WithToken(token string) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.Token = token
	}
}

// WithClientID sets the client ID for generating Bearer Token
func WithClientID(clientID string) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.ClientID = clientID
	}
}

// WithClientSecret sets the client secret for generating Bearer Token
func WithClientSecret(clientSecret string) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.ClientSecret = clientSecret
	}
}

// WithTokenProvider sets how the Bearer Token is provided (auto, static, service-user)
func WithTokenProvider(provider string) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.TokenProvider = provider
	}
}

// WithEnvironment sets the environment ID for environment-scoped commands
func WithEnvironment(env string) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.Environment = env
	}
}

// WithSpaceID sets the space ID for space-scoped commands
func WithSpaceID(spaceID string) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.SpaceID = spaceID
	}
}

// WithOutput sets the output format (json, yaml, pretty)
func WithOutput(format string) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.Output = format
	}
}

// WithDebug enables debug level logging
func WithDebug(debug bool) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.Debug = debug
	}
}

// WithInsecureSkipVerify skips verification of server certificate
func WithInsecureSkipVerify(skip bool) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.InsecureSkipVerify = skip
	}
}

// WithHTTPTimeout sets the timeout in minutes for all apollo requests
func WithHTTPTimeout(timeout int) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.HTTPTimeout = timeout
	}
}

// WithQuiet disables log output to stderr
func WithQuiet(quiet bool) ExecuteOption {
	return func(o *ExecuteOptions) {
		o.Quiet = quiet
	}
}
