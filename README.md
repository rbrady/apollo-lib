# Apollo Library for Go

A Go library that provides a clean, idiomatic interface for interacting with Apollo via the apollo-cli executable. This library follows a CQRS-inspired architecture where **services are the entrypoints**.

## Features

- **Simple API** - Services are directly constructable
- **Type-safe** - Strongly typed Go API for apollo-cli commands
- **Clean architecture** - Services → Handlers → Ports → Adapters
- **Easy to test** - Services use dependency injection via ports
- **Extensible** - Easily add support for new commands
- **Future-ready** - Designed to support direct API calls alongside CLI wrapper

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

    // Services are the entrypoint - create them directly
    versionSvc := apollo.NewVersionService()

    // Use the service
    version, err := versionSvc.GetVersionString(ctx)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Apollo CLI Version: %s\n", version)
}
```

## Architecture

**Services are entrypoints** following the CQRS-inspired architecture from [ARCHITECTURE.md](./ARCHITECTURE.md):

```
Services (public API - do wiring)
    ↓
Handlers (business logic when complex) [optional]
    ↓
Ports (interfaces)
    ↓
Adapters (infrastructure)
```

Users create services directly. Services hide infrastructure wiring. When business logic is simple (< ~50 LOC), it stays in the service method. When complex, it's promoted to a Handler.

## Available Services

### Version Service

Get apollo-cli version information:

```go
// Create service
versionSvc := apollo.NewVersionService()

// Get full version info
info, err := versionSvc.GetVersion(ctx)
fmt.Printf("Version: %s\n", info.Version)

// Or just the version string
version, err := versionSvc.GetVersionString(ctx)
```

### Configure Service

Manage Apollo CLI configuration:

```go
// Create service
configureSvc := apollo.NewConfigureService()

// Configure with client credentials
req := apollo.ConfigureRequest{
    ApolloURL:    "https://apollo.example.com",
    ClientID:     "your-client-id",
    ClientSecret: "your-client-secret",
}
err := configureSvc.Configure(ctx, req)

// Get current configuration
config, err := configureSvc.GetConfig(ctx)

// Update just the URL
err = configureSvc.UpdateURL(ctx, "https://new-apollo.example.com")

// Update token
err = configureSvc.UpdateToken(ctx, "new-token")
```

### Environment Service

Manage Apollo environments:

```go
// Create service
envSvc := apollo.NewEnvironmentService()

// List environments in a space
envs, err := envSvc.ListEnvironments(ctx, "space-123")

// Get a specific environment
env, err := envSvc.GetEnvironment(ctx, "env-456")

// Create a new environment
req := apollo.CreateEnvironmentRequest{
    Name:        "production",
    Description: "Production environment",
    SpaceID:     "space-123",
}
env, err := envSvc.CreateEnvironment(ctx, req)

// Delete an environment
err = envSvc.DeleteEnvironment(ctx, "env-456")
```

## Service Options

Services can be configured during construction:

```go
// Use custom apollo-cli binary path
versionSvc := apollo.NewVersionService(
    apollo.WithCLIPath("/custom/path/to/apollo-cli"),
)

// Use custom config file location
configureSvc := apollo.NewConfigureService(
    apollo.WithConfigPath("/custom/config.json"),
)

// Combine multiple options
envSvc := apollo.NewEnvironmentService(
    apollo.WithCLIPath("/usr/local/bin/apollo-cli"),
    apollo.WithConfigPath("~/.my-apollo-config.json"),
)
```

Available service options:
- `apollo.WithCLIPath(path)` - Set custom apollo-cli binary path
- `apollo.WithConfigPath(path)` - Set custom config file path

## Execute Options

Service methods support passing execution options to override defaults per-call:

```go
envSvc := apollo.NewEnvironmentService()

// Use custom Apollo URL for this specific call
envs, err := envSvc.ListEnvironments(ctx, "space-123",
    apollo.WithApolloURL("https://custom-apollo.com"),
    apollo.WithDebug(true),
)

// Use a different token
env, err := envSvc.GetEnvironment(ctx, "env-456",
    apollo.WithToken("custom-token"),
)

// Skip TLS verification
envs, err := envSvc.ListEnvironments(ctx, "space-123",
    apollo.WithInsecureSkipVerify(true),
)
```

Available execute options:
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

## Complete Example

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

    // Create services - they do their own wiring
    configureSvc := apollo.NewConfigureService()
    envSvc := apollo.NewEnvironmentService()

    // Configure Apollo
    err := configureSvc.Configure(ctx, apollo.ConfigureRequest{
        ApolloURL:    "https://apollo.example.com",
        ClientID:     "client-id",
        ClientSecret: "client-secret",
    })
    if err != nil {
        log.Fatal(err)
    }

    // List environments
    envs, err := envSvc.ListEnvironments(ctx, "space-123")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Found %d environments\n", len(envs))
    for _, env := range envs {
        fmt.Printf("- %s (%s)\n", env.Name, env.ID)
    }

    // Create a new environment with execute options
    newEnv, err := envSvc.CreateEnvironment(ctx,
        apollo.CreateEnvironmentRequest{
            Name:        "staging",
            Description: "Staging environment",
            SpaceID:     "space-123",
        },
        apollo.WithDebug(true),
    )
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Created environment: %s\n", newEnv.ID)
}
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

### Current (Phase 1)

- ✅ Version Service
- ✅ Configure Service
- ✅ Environment Service

### Next If We Continue (Phase 2)

- Product Service
- Product Release Service
- Bundle Service
- Module Service

### Future (Phase 3+)

- Registry Service
- ACR Service
- Release Channel Service
- Pipeline Service
- Entity Service
- Direct API client (bypass CLI)

## Error Handling

The library provides standard error handling:

```go
env, err := envSvc.GetEnvironment(ctx, "env-123")
if err != nil {
    // Handle error
    log.Printf("Failed to get environment: %v", err)
}
```

Custom error types are available for specific error handling needs (see `pkg/errors/`).

## Contributing

1. Review [ARCHITECTURE.md](./ARCHITECTURE.md) for architectural guidelines
2. Follow the existing patterns:
   - **Services are entrypoints** - Users create services directly
   - Services do their own wiring (hide infrastructure in constructor)
   - Keep service methods small (< ~50 LOC)
   - Promote to handlers when methods grow complex
   - Use ports for dependencies

## Support

For issues and questions, please file an issue in the GitHub repository.
