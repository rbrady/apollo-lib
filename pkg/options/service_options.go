package options

import "github.com/grafana/apollo-lib/internal/ports"

// ServiceOptions contains common options for services
type ServiceOptions struct {
	ExecuteOptions []ports.ExecuteOption
}

// ServiceOption is a functional option for configuring services
type ServiceOption func(*ServiceOptions)

// WithExecuteOptions sets execute options for service operations
func WithExecuteOptions(opts ...ports.ExecuteOption) ServiceOption {
	return func(so *ServiceOptions) {
		so.ExecuteOptions = opts
	}
}

// ApplyServiceOptions applies service options and returns execute options
func ApplyServiceOptions(opts ...ServiceOption) []ports.ExecuteOption {
	so := &ServiceOptions{}
	for _, opt := range opts {
		opt(so)
	}
	return so.ExecuteOptions
}
