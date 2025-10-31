package services

import (
	"context"
	"errors"
	"testing"

	"github.com/grafana/apollo-lib/internal/domain/environment"
)

func TestEnvironmentService_ListEnvironments(t *testing.T) {
	tests := []struct {
		name     string
		spaceID  string
		mockResp []byte
		mockErr  error
		wantLen  int
		wantErr  bool
	}{
		{
			name:     "successful list",
			spaceID:  "space-123",
			mockResp: []byte(`[{"id":"env-1","name":"Production","space_id":"space-123"},{"id":"env-2","name":"Staging","space_id":"space-123"}]`),
			mockErr:  nil,
			wantLen:  2,
			wantErr:  false,
		},
		{
			name:     "empty space ID",
			spaceID:  "",
			mockResp: nil,
			mockErr:  nil,
			wantLen:  0,
			wantErr:  true,
		},
		{
			name:     "CLI error",
			spaceID:  "space-123",
			mockResp: nil,
			mockErr:  errors.New("command failed"),
			wantLen:  0,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCLI := &mockCLIExecutor{
				response: tt.mockResp,
				err:      tt.mockErr,
			}

			svc := NewEnvironmentService(mockCLI, nil)
			envs, err := svc.ListEnvironments(context.Background(), tt.spaceID)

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

			if len(envs) != tt.wantLen {
				t.Errorf("got %d environments, want %d", len(envs), tt.wantLen)
			}

			// Verify correct args were passed
			if len(mockCLI.lastArgs) != 2 || mockCLI.lastArgs[0] != "environment" || mockCLI.lastArgs[1] != "list" {
				t.Errorf("expected args [environment list], got %v", mockCLI.lastArgs)
			}
		})
	}
}

func TestEnvironmentService_GetEnvironment(t *testing.T) {
	tests := []struct {
		name     string
		envID    string
		mockResp []byte
		mockErr  error
		wantName string
		wantErr  bool
	}{
		{
			name:     "successful get",
			envID:    "env-123",
			mockResp: []byte(`{"id":"env-123","name":"Production","space_id":"space-1"}`),
			mockErr:  nil,
			wantName: "Production",
			wantErr:  false,
		},
		{
			name:     "empty environment ID",
			envID:    "",
			mockResp: nil,
			mockErr:  nil,
			wantName: "",
			wantErr:  true,
		},
		{
			name:     "CLI error",
			envID:    "env-123",
			mockResp: nil,
			mockErr:  errors.New("not found"),
			wantName: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCLI := &mockCLIExecutor{
				response: tt.mockResp,
				err:      tt.mockErr,
			}

			svc := NewEnvironmentService(mockCLI, nil)
			env, err := svc.GetEnvironment(context.Background(), tt.envID)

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

			if env.Name != tt.wantName {
				t.Errorf("got name %q, want %q", env.Name, tt.wantName)
			}

			// Verify correct args were passed
			expectedArgs := []string{"environment", "get", tt.envID}
			if len(mockCLI.lastArgs) != len(expectedArgs) {
				t.Errorf("expected args %v, got %v", expectedArgs, mockCLI.lastArgs)
			}
		})
	}
}

func TestEnvironmentService_CreateEnvironment(t *testing.T) {
	tests := []struct {
		name     string
		req      environment.CreateEnvironmentRequest
		mockResp []byte
		mockErr  error
		wantErr  bool
	}{
		{
			name: "successful create",
			req: environment.CreateEnvironmentRequest{
				Name:    "Production",
				SpaceID: "space-123",
			},
			mockResp: []byte(`{"id":"env-new","name":"Production","space_id":"space-123"}`),
			mockErr:  nil,
			wantErr:  false,
		},
		{
			name: "missing name",
			req: environment.CreateEnvironmentRequest{
				SpaceID: "space-123",
			},
			mockResp: nil,
			mockErr:  nil,
			wantErr:  true,
		},
		{
			name: "missing space ID",
			req: environment.CreateEnvironmentRequest{
				Name: "Production",
			},
			mockResp: nil,
			mockErr:  nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCLI := &mockCLIExecutor{
				response: tt.mockResp,
				err:      tt.mockErr,
			}

			svc := NewEnvironmentService(mockCLI, nil)
			env, err := svc.CreateEnvironment(context.Background(), tt.req)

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

			if env.Name != tt.req.Name {
				t.Errorf("got name %q, want %q", env.Name, tt.req.Name)
			}
		})
	}
}

func TestEnvironmentService_DeleteEnvironment(t *testing.T) {
	tests := []struct {
		name    string
		envID   string
		mockErr error
		wantErr bool
	}{
		{
			name:    "successful delete",
			envID:   "env-123",
			mockErr: nil,
			wantErr: false,
		},
		{
			name:    "empty environment ID",
			envID:   "",
			mockErr: nil,
			wantErr: true,
		},
		{
			name:    "CLI error",
			envID:   "env-123",
			mockErr: errors.New("delete failed"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCLI := &mockCLIExecutor{
				response: []byte("{}"),
				err:      tt.mockErr,
			}

			svc := NewEnvironmentService(mockCLI, nil)
			err := svc.DeleteEnvironment(context.Background(), tt.envID)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
