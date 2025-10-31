# Apollo Library for Go

A Go library that provides a clean, idiomatic interface for interacting with Apollo via the apollo-cli executable. This library follows a CQRS-inspired architecture with ports and adapters pattern.

## Features

- **Type-safe Go API** for apollo-cli commands
- **Clean architecture** with clear separation of concerns
- **Easy to test** with mockable interfaces
- **Extensible** - easily add support for new commands
- **Future-ready** - designed to support direct API calls alongside CLI wrapper

## Installation

```bash
go get github.com/grafana/apollo-lib
```

## Prerequisites

- Go 1.21 or higher
- `apollo-cli` binary installed and accessible in your PATH
- Valid Apollo credentials (client ID/secret or token)

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/grafana/apollo-lib"
)

func main() {
    ctx := context.Background()

    // Create Apollo client - single entrypoint!
    client := apollo.NewClient()

    // Use the service
    version, err := client.Version.GetVersionString(ctx)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Apollo CLI Version: %s\n", version)
}
```

## Architecture

The library provides **services as entrypoints** through a simple Client API:

```go
client := apollo.NewClient()

// All services available through the client
client.Version      // Version operations
client.Configure    // Configuration management
client.Environment  // Environment operations
```

Internally, it follows a **CQRS-inspired architecture** with **ports and adapters pattern**, but this is completely hidden from library users. See [ARCHITECTURE.md](./ARCHITECTURE.md) for detailed architectural guidelines.

## Available Services

### Phase 1 (Current) - Foundation

#### Version Service

Get apollo-cli version information:

```go
client := apollo.NewClient()

// Get full version info
info, err := client.Version.GetVersion(ctx)
fmt.Printf("Version: %s\n", info.Version)

// Or just the version string
version, err := client.Version.GetVersionString(ctx)
```

#### Configure Service

Manage Apollo CLI configuration:

```go
client := apollo.NewClient()

// Configure with client credentials
req := apollo.ConfigureRequest{
    ApolloURL:    "https://apollo.example.com",
    ClientID:     "your-client-id",
    ClientSecret: "your-client-secret",
}
err := client.Configure.Configure(ctx, req)

// Get current configuration
config, err := client.Configure.GetConfig(ctx)

// Update just the URL
err = client.Configure.UpdateURL(ctx, "https://new-apollo.example.com")

// Update token
err = client.Configure.UpdateToken(ctx, "new-token")
```

#### Environment Service

Manage Apollo environments:

```go
client := apollo.NewClient()

// List environments in a space
envs, err := client.Environment.ListEnvironments(ctx, "space-123")

// Get a specific environment
env, err := client.Environment.GetEnvironment(ctx, "env-456")

// Create a new environment
req := apollo.CreateEnvironmentRequest{
    Name:        "production",
    Description: "Production environment",
    SpaceID:     "space-123",
}
env, err := client.Environment.CreateEnvironment(ctx, req)

// Delete an environment
err = client.Environment.DeleteEnvironment(ctx, "env-456")
```

### Passing Options

All service methods support passing additional execution options to override defaults:

```go
client := apollo.NewClient()

// Use custom Apollo URL for a specific call
envs, err := client.Environment.ListEnvironments(ctx, "space-123",
    apollo.WithApolloURL("https://custom-apollo.com"),
    apollo.WithDebug(true),
)

// Use a different token
env, err := client.Environment.GetEnvironment(ctx, "env-456",
    apollo.WithToken("custom-token"),
)

// Skip TLS verification
envs, err := client.Environment.ListEnvironments(ctx, "space-123",
    apollo.WithInsecureSkipVerify(true),
)
```

Available options:
- `apollo.WithApolloURL(url)` - Set Apollo base URL
- `apollo.WithToken(token)` - Set bearer token
- `apollo.WithClientID(id)` - Set client ID
- `apollo.WithClientSecret(secret)` - Set client secret
- `apollo.WithTokenProvider(provider)` - Set token provider (auto, static, service-user)
- `apollo.WithEnvironment(env)` - Set environment ID
- `apollo.WithSpaceID(space)` - Set space ID
- `apollo.WithOutput(format)` - Set output format (json, yaml, pretty)
- `apollo.WithDebug(bool)` - Enable debug logging
- `apollo.WithInsecureSkipVerify(bool)` - Skip TLS verification
- `apollo.WithHTTPTimeout(minutes)` - Set HTTP timeout
- `apollo.WithQuiet(bool)` - Suppress log output

### Client Options

You can customize the client during initialization:

```go
// Use a custom apollo-cli binary path
client := apollo.NewClient(
    apollo.WithCLIPath("/custom/path/to/apollo-cli"),
)

// Use a custom config file location
client := apollo.NewClient(
    apollo.WithConfigPath("/custom/config.json"),
)

// Combine multiple options
client := apollo.NewClient(
    apollo.WithCLIPath("/usr/local/bin/apollo-cli"),
    apollo.WithConfigPath("~/.my-apollo-config.json"),
)
```

## Testing

The library includes comprehensive unit tests:

```bash
# Run all tests
go test ./...

# Run with coverage
go test ./... -cover

# Run specific service tests
go test ./internal/application/services/... -v
```

### Testing Your Code

For testing code that uses apollo-lib, you can create mock implementations of the services, or use dependency injection patterns. Test utilities are coming in a future release.

## Examples

See [cmd/example/main.go](./cmd/example/main.go) for complete working examples.

Run the examples:

```bash
# Set up environment
export APOLLO_URL="https://apollo.example.com"
export APOLLO_CLIENT_ID="your-client-id"
export APOLLO_CLIENT_SECRET="your-client-secret"
export APOLLO_SPACE_ID="your-space-id"

# Run example
go run ./cmd/example/
```

## Development Roadmap

See [plan.md](./plan.md) for the complete implementation roadmap.

### Coming Soon

**Phase 2** - Core Services:
- Product Service
- Product Release Service
- Bundle Service
- Module Service

**Phase 3** - Additional Services:
- Registry Service
- ACR Service
- Release Channel Service
- Pipeline Service
- Entity Service

**Phase 5** - Direct API Integration:
- API client adapter (bypass CLI)
- Hybrid mode (CLI + API)
- Token management
- Retry/circuit breaker middleware

## Contributing

1. Review [ARCHITECTURE.md](./ARCHITECTURE.md) for architectural guidelines
2. Follow the existing patterns:
   - Start with service methods
   - Promote to handlers when methods exceed ~50 LOC
   - Add comprehensive tests
   - Use ports for dependencies

## Error Handling

The library provides custom error types in `pkg/errors/`:

```go
import "github.com/grafana/apollo-lib/pkg/errors"

// Standard errors
errors.ErrCLINotFound
errors.ErrInvalidConfig
errors.ErrNotFound
errors.ErrUnauthorized
errors.ErrInvalidInput
errors.ErrTimeout
errors.ErrCLIExecution

// Custom error types
errors.NewCLIError(command, args, stderr, err)
errors.NewValidationError(field, message)
errors.NewNotFoundError(resource, id)
```

## Support

For issues and questions, please file an issue in the GitHub repository.
