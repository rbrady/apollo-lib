package services

import (
	"context"
	"errors"
	"testing"

	"github.com/grafana/apollo-lib/internal/ports"
)

// mockCLIExecutor is a mock implementation of ports.CLIExecutor for testing
type mockCLIExecutor struct {
	response []byte
	err      error
	lastArgs []string
	lastOpts []ports.ExecuteOption
}

func (m *mockCLIExecutor) Execute(ctx context.Context, args []string, opts ...ports.ExecuteOption) ([]byte, error) {
	m.lastArgs = args
	m.lastOpts = opts
	return m.response, m.err
}

func TestVersionService_GetVersion(t *testing.T) {
	tests := []struct {
		name        string
		mockResp    []byte
		mockErr     error
		wantVersion string
		wantErr     bool
	}{
		{
			name:        "successful JSON response",
			mockResp:    []byte(`{"version":"1.2.3","git_commit":"abc123","build_date":"2024-01-01"}`),
			mockErr:     nil,
			wantVersion: "1.2.3",
			wantErr:     false,
		},
		{
			name:        "plain text response",
			mockResp:    []byte("1.2.3\n"),
			mockErr:     nil,
			wantVersion: "1.2.3",
			wantErr:     false,
		},
		{
			name:        "CLI error",
			mockResp:    nil,
			mockErr:     errors.New("command failed"),
			wantVersion: "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCLI := &mockCLIExecutor{
				response: tt.mockResp,
				err:      tt.mockErr,
			}

			svc := NewVersionService(mockCLI)
			versionInfo, err := svc.GetVersion(context.Background())

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if versionInfo.Version != tt.wantVersion {
				t.Errorf("got version %q, want %q", versionInfo.Version, tt.wantVersion)
			}

			// Verify correct args were passed
			if len(mockCLI.lastArgs) != 1 || mockCLI.lastArgs[0] != "version" {
				t.Errorf("expected args [version], got %v", mockCLI.lastArgs)
			}
		})
	}
}

func TestVersionService_GetVersionString(t *testing.T) {
	mockCLI := &mockCLIExecutor{
		response: []byte(`{"version":"1.2.3"}`),
		err:      nil,
	}

	svc := NewVersionService(mockCLI)
	version, err := svc.GetVersionString(context.Background())

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if version != "1.2.3" {
		t.Errorf("got version %q, want %q", version, "1.2.3")
	}
}
