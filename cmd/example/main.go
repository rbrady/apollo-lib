package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/grafana/apollo-lib"
)

func main() {
	ctx := context.Background()

	// Example 1: Get version
	fmt.Println("=== Example 1: Get Version ===")
	if err := exampleGetVersion(ctx); err != nil {
		log.Printf("Error getting version: %v\n", err)
	}
	fmt.Println()

	// Example 2: Configure Apollo CLI
	fmt.Println("=== Example 2: Configure Apollo CLI ===")
	if err := exampleConfigure(ctx); err != nil {
		log.Printf("Error configuring: %v\n", err)
	}
	fmt.Println()

	// Example 3: List environments (requires valid configuration)
	fmt.Println("=== Example 3: List Environments ===")
	if err := exampleListEnvironments(ctx); err != nil {
		log.Printf("Error listing environments: %v\n", err)
	}
	fmt.Println()

	// Example 4: Get a specific environment (requires valid configuration)
	fmt.Println("=== Example 4: Get Environment ===")
	if err := exampleGetEnvironment(ctx); err != nil {
		log.Printf("Error getting environment: %v\n", err)
	}
	fmt.Println()

	// Example 5: Create an environment (requires valid configuration)
	fmt.Println("=== Example 5: Create Environment ===")
	if err := exampleCreateEnvironment(ctx); err != nil {
		log.Printf("Error creating environment: %v\n", err)
	}
}

func exampleGetVersion(ctx context.Context) error {
	// Services are the entrypoint - create them directly
	versionSvc := apollo.NewVersionService()

	versionInfo, err := versionSvc.GetVersion(ctx)
	if err != nil {
		return fmt.Errorf("failed to get version: %w", err)
	}

	fmt.Printf("Apollo CLI Version: %s\n", versionInfo.Version)
	if versionInfo.GitCommit != "" {
		fmt.Printf("Git Commit: %s\n", versionInfo.GitCommit)
	}
	if versionInfo.BuildDate != "" {
		fmt.Printf("Build Date: %s\n", versionInfo.BuildDate)
	}

	return nil
}

func exampleConfigure(ctx context.Context) error {
	// Create the service
	configureSvc := apollo.NewConfigureService()

	// Check if configuration already exists
	existingConfig, err := configureSvc.GetConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to get config: %w", err)
	}

	if existingConfig.ApolloURL != "" {
		fmt.Printf("Apollo CLI is already configured:\n")
		fmt.Printf("  URL: %s\n", existingConfig.ApolloURL)
		fmt.Printf("  Token Provider: %s\n", existingConfig.TokenProvider)
		return nil
	}

	// Example configuration (using environment variables)
	apolloURL := os.Getenv("APOLLO_URL")
	clientID := os.Getenv("APOLLO_CLIENT_ID")
	clientSecret := os.Getenv("APOLLO_CLIENT_SECRET")

	if apolloURL == "" {
		fmt.Println("Apollo CLI not configured. Set APOLLO_URL, APOLLO_CLIENT_ID, and APOLLO_CLIENT_SECRET to configure.")
		return nil
	}

	req := apollo.ConfigureRequest{
		ApolloURL:    apolloURL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}

	if err := configureSvc.Configure(ctx, req); err != nil {
		return fmt.Errorf("failed to configure: %w", err)
	}

	fmt.Println("Apollo CLI configured successfully!")
	return nil
}

func exampleListEnvironments(ctx context.Context) error {
	spaceID := os.Getenv("APOLLO_SPACE_ID")
	if spaceID == "" {
		fmt.Println("Set APOLLO_SPACE_ID environment variable to list environments")
		return nil
	}

	// Create the service
	envSvc := apollo.NewEnvironmentService()

	// Use the service
	environments, err := envSvc.ListEnvironments(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("failed to list environments: %w", err)
	}

	fmt.Printf("Found %d environments in space %s:\n", len(environments), spaceID)
	for _, env := range environments {
		data, _ := json.MarshalIndent(env, "  ", "  ")
		fmt.Printf("  %s\n", string(data))
	}

	return nil
}

func exampleGetEnvironment(ctx context.Context) error {
	envID := os.Getenv("APOLLO_ENV_ID")
	if envID == "" {
		fmt.Println("Set APOLLO_ENV_ID environment variable to get environment details")
		return nil
	}

	// Create the service
	envSvc := apollo.NewEnvironmentService()

	env, err := envSvc.GetEnvironment(ctx, envID)
	if err != nil {
		return fmt.Errorf("failed to get environment: %w", err)
	}

	fmt.Printf("Environment Details:\n")
	data, _ := json.MarshalIndent(env, "  ", "  ")
	fmt.Printf("%s\n", string(data))

	return nil
}

func exampleCreateEnvironment(ctx context.Context) error {
	spaceID := os.Getenv("APOLLO_SPACE_ID")
	envName := os.Getenv("APOLLO_NEW_ENV_NAME")

	if spaceID == "" || envName == "" {
		fmt.Println("Set APOLLO_SPACE_ID and APOLLO_NEW_ENV_NAME environment variables to create an environment")
		return nil
	}

	req := apollo.CreateEnvironmentRequest{
		Name:        envName,
		Description: "Created by apollo-lib example",
		SpaceID:     spaceID,
	}

	// Create the service - can pass options for custom CLI path, etc.
	envSvc := apollo.NewEnvironmentService()

	// Pass execute options for this specific call
	env, err := envSvc.CreateEnvironment(ctx, req,
		apollo.WithOutput("json"),
		apollo.WithDebug(true),
	)
	if err != nil {
		return fmt.Errorf("failed to create environment: %w", err)
	}

	fmt.Printf("Created environment:\n")
	data, _ := json.MarshalIndent(env, "  ", "  ")
	fmt.Printf("%s\n", string(data))

	return nil
}
