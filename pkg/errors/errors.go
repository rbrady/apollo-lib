package errors

import (
	"errors"
	"fmt"
)

var (
	// ErrCLINotFound is returned when apollo-cli binary cannot be found
	ErrCLINotFound = errors.New("apollo-cli binary not found")

	// ErrInvalidConfig is returned when configuration is invalid
	ErrInvalidConfig = errors.New("invalid configuration")

	// ErrNotFound is returned when a resource is not found
	ErrNotFound = errors.New("resource not found")

	// ErrUnauthorized is returned when authentication fails
	ErrUnauthorized = errors.New("unauthorized")

	// ErrInvalidInput is returned when input validation fails
	ErrInvalidInput = errors.New("invalid input")

	// ErrTimeout is returned when an operation times out
	ErrTimeout = errors.New("operation timed out")

	// ErrCLIExecution is returned when CLI execution fails
	ErrCLIExecution = errors.New("cli execution failed")
)

// CLIError wraps CLI execution errors with additional context
type CLIError struct {
	Command string
	Args    []string
	Stderr  string
	Err     error
}

func (e *CLIError) Error() string {
	if e.Stderr != "" {
		return fmt.Sprintf("cli command '%s %v' failed: %v: %s", e.Command, e.Args, e.Err, e.Stderr)
	}
	return fmt.Sprintf("cli command '%s %v' failed: %v", e.Command, e.Args, e.Err)
}

func (e *CLIError) Unwrap() error {
	return e.Err
}

// NewCLIError creates a new CLI error
func NewCLIError(command string, args []string, stderr string, err error) *CLIError {
	return &CLIError{
		Command: command,
		Args:    args,
		Stderr:  stderr,
		Err:     err,
	}
}

// ValidationError wraps validation errors with field information
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

// NotFoundError wraps not found errors with resource information
type NotFoundError struct {
	Resource string
	ID       string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found: %s", e.Resource, e.ID)
}

// NewNotFoundError creates a new not found error
func NewNotFoundError(resource, id string) *NotFoundError {
	return &NotFoundError{
		Resource: resource,
		ID:       id,
	}
}
