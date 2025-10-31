package cli

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"

	"github.com/grafana/apollo-lib/internal/ports"
)

// Executor is a concrete implementation of ports.CLIExecutor
type Executor struct {
	// CLIPath is the path to the apollo-cli binary
	CLIPath string
}

// NewExecutor creates a new CLI executor
func NewExecutor(cliPath string) *Executor {
	if cliPath == "" {
		cliPath = "apollo-cli" // Use PATH by default
	}
	return &Executor{
		CLIPath: cliPath,
	}
}

// Execute runs apollo-cli with the given arguments and options
func (e *Executor) Execute(ctx context.Context, args []string, opts ...ports.ExecuteOption) ([]byte, error) {
	// Apply options
	options := &ports.ExecuteOptions{
		Output:      "json", // Default to JSON output
		HTTPTimeout: 5,      // Default 5 minutes
	}
	for _, opt := range opts {
		opt(options)
	}

	// Build full command with flags
	fullArgs := e.buildArgs(args, options)

	// Create command with context
	cmd := exec.CommandContext(ctx, e.CLIPath, fullArgs...)

	// Capture output
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Execute
	err := cmd.Run()
	if err != nil {
		// Include stderr in error message
		if stderr.Len() > 0 {
			return nil, fmt.Errorf("apollo-cli error: %w: %s", err, stderr.String())
		}
		return nil, fmt.Errorf("apollo-cli error: %w", err)
	}

	return stdout.Bytes(), nil
}

// buildArgs constructs the full argument list with flags from options
func (e *Executor) buildArgs(args []string, options *ports.ExecuteOptions) []string {
	fullArgs := make([]string, 0, len(args)+20)
	fullArgs = append(fullArgs, args...)

	// Add global flags
	if options.ApolloURL != "" {
		fullArgs = append(fullArgs, "--apollo-url", options.ApolloURL)
	}
	if options.Token != "" {
		fullArgs = append(fullArgs, "--apollo-token", options.Token)
	}
	if options.ClientID != "" {
		fullArgs = append(fullArgs, "--apollo-client-id", options.ClientID)
	}
	if options.ClientSecret != "" {
		fullArgs = append(fullArgs, "--apollo-client-secret", options.ClientSecret)
	}
	if options.TokenProvider != "" {
		fullArgs = append(fullArgs, "--apollo-token-provider", options.TokenProvider)
	}
	if options.Environment != "" {
		fullArgs = append(fullArgs, "--environment", options.Environment)
	}
	if options.SpaceID != "" {
		fullArgs = append(fullArgs, "--space-id", options.SpaceID)
	}
	if options.Output != "" {
		fullArgs = append(fullArgs, "--output", options.Output)
	}
	if options.Debug {
		fullArgs = append(fullArgs, "--debug")
	}
	if options.InsecureSkipVerify {
		fullArgs = append(fullArgs, "--insecure-skip-verify")
	}
	if options.HTTPTimeout > 0 {
		fullArgs = append(fullArgs, "--http-timeout", strconv.Itoa(options.HTTPTimeout))
	}
	if options.Quiet {
		fullArgs = append(fullArgs, "--quiet")
	}

	return fullArgs
}
