package apollo

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/grafana/apollo-lib/internal/infrastructure/cli"
	"github.com/grafana/apollo-lib/internal/ports"
)

// VersionService provides version information for apollo-cli
type VersionService struct {
	cli ports.CLIExecutor
}

// NewVersionService creates a new version service.
// The service does its own wiring - infrastructure is hidden from the user.
func NewVersionService(opts ...ServiceOption) *VersionService {
	cfg := applyServiceOptions(opts)

	// Service wires up its own infrastructure
	cliExecutor := cli.NewExecutor(cfg.CLIPath)

	return &VersionService{
		cli: cliExecutor,
	}
}

// VersionInfo contains version information
type VersionInfo struct {
	Version   string `json:"version"`
	GitCommit string `json:"git_commit,omitempty"`
	BuildDate string `json:"build_date,omitempty"`
}

// GetVersion returns the apollo-cli version information
func (s *VersionService) GetVersion(ctx context.Context) (*VersionInfo, error) {
	args := []string{"version"}
	opts := []ports.ExecuteOption{
		ports.WithOutput("json"),
		ports.WithQuiet(true), // Suppress log output for version check
	}

	output, err := s.cli.Execute(ctx, args, opts...)
	if err != nil {
		return nil, err
	}

	var versionInfo VersionInfo
	if err := json.Unmarshal(output, &versionInfo); err != nil {
		// If JSON parsing fails, try to extract version from plain text
		version := strings.TrimSpace(string(output))
		versionInfo = VersionInfo{Version: version}
	}

	return &versionInfo, nil
}

// GetVersionString returns just the version string
func (s *VersionService) GetVersionString(ctx context.Context) (string, error) {
	info, err := s.GetVersion(ctx)
	if err != nil {
		return "", err
	}
	return info.Version, nil
}
