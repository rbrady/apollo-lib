# Apollo CLI Documentation

The Apollo CLI provides a flexible way to interact with Apollo. It can be used to manually publish new Product Releases and as an alternative to the UI for retrieving Apollo metadata (such as which Environments and Products are currently managed by Apollo).

The CLI is supported on Linux, MacOS (Darwin), and Windows.

## Installation

To install the Apollo CLI, follow the instructions provided in the [Apollo CLI getting started guide](../apollo-getting-started/apollo-cli-getting-started.md).

## Usage

```bash
apollo-cli [command]
```

## Global Flags

These flags are available for all commands:

| Flag | Description | Default |
|------|-------------|---------|
| `--apollo-client-id` | Client ID to use for generating Bearer Token | |
| `--apollo-client-secret` | Client secret to use for generating Bearer Token | |
| `--apollo-token` | Bearer Token to use for authenticated endpoints | |
| `--apollo-token-provider` | Specifies how the Bearer Token used for authenticated Apollo endpoint calls is provided. Valid values are "auto", "static", or "service-user" | `auto` |
| `--apollo-url` | Base URL for Apollo that is used to derive the API endpoints | |
| `--debug` | Enable debug level logging | `false` |
| `-e, --environment` | Environment ID (including suffix) to use for environment-scoped commands | |
| `--http-timeout` | Timeout in minutes for all apollo requests | `5` |
| `-k, --insecure-skip-verify` | Skip verification of server certificate | `false` |
| `-o, --output` | Output format (json, yaml, pretty) | `pretty` |
| `--quiet` | Do not print log output to stderr | `false` |
| `--space-id` | Space ID to use for certain space-scoped commands | |
| `-h, --help` | Help for apollo-cli | |

### Token Provider Details

The `--apollo-token-provider` flag controls authentication:
- **auto**: Uses either `--apollo-token` or generates a token from `--apollo-client-id` and `--apollo-client-secret` (errors if both are set)
- **static**: Uses the token provided by `--apollo-token`
- **service-user**: Uses `--apollo-client-id` and `--apollo-client-secret` to generate a token from Multipass

## Available Commands

### acr

Manages an artifact registry.

**Subcommands:**
- `blob` - Manages blobs in the registry
- `find` - Searches the registry for the provided digest
- `image` - Manages images in the registry
- `manifest` - Manages manifests in an artifact registry
- `repository` - Manages repository in an artifact registry

### bootstrap

Manage Apollo bootstraps.

**Subcommands:**
- `report` - Report hub-bootstrap summary

### bundle

Manage Apollo bundles.

**Subcommands:**
- `analyze` - Analyze a bundle
- `assemble` - Assembles an Apollo Export bundle from multiple archives. An archive is a tarball that contains a subset of the bundle content
- `download` - Download a bundle
- `get` - Get bundle metadata
- `keys` - Manage bundle trusted keys
- `layer` - Manage bundle layers
- `policy` - Manage bundle retention policies
- `transfer` - Watch a bundling pipeline for new bundles and automatically transfer bundles to the configured destination hub
- `upload` - Uploads an Apollo Export bundle

### cac

Run commands using CAC card.

**Subcommands:**
- `certificate` - Interact with certificates
- `manifest` - Interact with bundle manifests with CAC card
- `slot` - Interact with hardware token slots

### completion

Generate the autocompletion script for the specified shell.

### configure

Updates configuration file that Apollo CLI references to authenticate and interact with Apollo. This command only needs to be run once during setup to set the URL and credentials for your Apollo installation.

### entity

Manage Apollo entities.

**Subcommands:**
- `install` - Install a new helm-chart or asset entity in an Apollo environment
- `list` - Lists the entities in the specified Apollo environment

### environment

Manage Apollo Environments.

**Subcommands:**
- `config` - Manage Apollo Environment Config
- `create` - Creates a new Apollo Environment
- `delete` - Opens a change request to delete an Apollo Environment
- `get` - Get a single Environment
- `list` - List Environments
- `manifest` - Commands to generate a manifest for an Environment
- `simulation` - Simulate Upgrades to the Apollo Environment
- `transition` - Transition the environment state source(s) of an environment

### helm-chart

Apollo-specific helm chart utilities.

**Subcommands:**
- `validate` - Runs a set of validation checks on the supplied helm chart to ensure compatibility with an Apollo environment

### help

Help about any command.

### hub-bootstrap

Bootstrap a new Apollo Hub.

### lilliput

Experimental commands to locally perform Lilliput operations on chunked bundles.

### local

Interact with Local Apollo (AAB-chart / AAB-MM). To use these commands, make sure to enable V2 experimental commands, and run the CLI from within the k8s cluster that AAB is running on.

**Flags:**
- `--port-forward` - Override default Node Port behavior and use port-forwarding instead (not supported for Mission Manager players)

**Subcommands:**
- `agent` - Interact with agents in the spoke environment
- `bundle` - Manage Apollo bundles in Local Apollo
- `debug` - Troubleshoot issues with Local Apollo
- `entity` - Interact with entities in the spoke environment
- `hub` - Interact with hubs in local environment
- `plan` - Manage plans in the spoke environment
- `product-release` - Manage product releases in Local Apollo

### module

Manage Apollo modules.

**Subcommands:**
- `create` - Creates a new module
- `diff` - Diff two module definitions
- `evaluate` - Evaluates a module definition to predict how it could behave when installed
- `flatten` - Flatten a composite module definition
- `footprint` - Commands for module footprint operations
- `get` - Get a single Apollo module by product ID
- `init` - Generates a module definition locally from an apollo environment
- `install` - Install a module by product ID into an Apollo environment
- `list` - List Apollo modules
- `lock` - Generate a lock file for the full module definition including all submodules
- `migrate` - Migrates to new Module Definition format where submodules reference product release SLS versions
- `update` - Updates the revisions of every submodule to latest

### pipeline

Manage Apollo bundling pipelines.

**Subcommands:**
- `build` - Build a pipeline with optional incremental tokens
- `bundle` - Operations related to pipeline bundles
- `create` - Create a new pipeline from configuration
- `get` - Get a pipeline's configuration

### product

Interact with Apollo products.

**Subcommands:**
- `list` - Lists all products

### product-release

Manage Apollo product releases.

**Subcommands:**
- `asset` - Commands for working with assets
- `create` - Creates a new product release in Apollo from an Apollo product manifest file or a product TGZ
- `footprint` - Commands for product-release footprint operations
- `get` - Get a single product release
- `helm-chart` - Manage a helm-chart product-release
- `init` - Initializes the Apollo artifacts for a new product release
- `list` - List product releases
- `terraform` - Commands for working with terraform
- `verify` - Verifies that the specified manifest is valid

### registry

Interact with Apollo Container Registry (ACR).

**Subcommands:**
- `recover` - Attempts to recovery garbage collected content in ACR

### release-channel

Manage Apollo Release Channels.

**Subcommands:**
- `add` - Add reported versions from an environment and/or a YAML file of Maven coordinates to a Release Channel

### version

Print apollo-cli version.

### vulnerability

Manage vulnerability scan reports and suppressions.

**Subcommands:**
- `scan` - Manage third party vulnerability scans
- `suppression` - Manage vulnerability suppressions

## Examples

### Basic Configuration

```bash
# Configure Apollo CLI with your installation
apollo-cli configure

# List all environments
apollo-cli environment list

# Get a specific environment
apollo-cli environment get -e my-environment-id
```

### Working with Products

```bash
# List all products
apollo-cli product list

# List product releases
apollo-cli product-release list

# Get a specific product release
apollo-cli product-release get <product-id>
```

### Bundle Management

```bash
# Download a bundle
apollo-cli bundle download <bundle-id>

# Upload a bundle
apollo-cli bundle upload <bundle-path>

# Analyze a bundle
apollo-cli bundle analyze <bundle-id>
```

### Module Operations

```bash
# List modules
apollo-cli module list

# Install a module
apollo-cli module install -e <environment-id> <product-id>

# Generate module definition from environment
apollo-cli module init -e <environment-id>
```

### Entity Management

```bash
# List entities in an environment
apollo-cli entity list -e <environment-id>

# Install an entity
apollo-cli entity install -e <environment-id> <entity-spec>
```

### Output Formats

```bash
# Get environment in JSON format
apollo-cli environment get -e my-env -o json

# Get environment in YAML format
apollo-cli environment get -e my-env -o yaml

# Get environment in pretty format (default)
apollo-cli environment get -e my-env -o pretty
```

### Authentication

```bash
# Using a static bearer token
apollo-cli --apollo-token <token> environment list

# Using service user credentials
apollo-cli --apollo-client-id <id> --apollo-client-secret <secret> environment list

# Skip certificate verification (for testing)
apollo-cli -k environment list
```

## Getting Help

For more information about any command, use the `--help` flag:

```bash
apollo-cli [command] --help
apollo-cli [command] [subcommand] --help
```

For example:
```bash
apollo-cli environment --help
apollo-cli bundle upload --help
```
