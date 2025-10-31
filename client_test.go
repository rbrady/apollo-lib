package apollo

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	client := NewClient()

	if client == nil {
		t.Fatal("NewClient() returned nil")
	}

	if client.Version == nil {
		t.Error("Version service is nil")
	}

	if client.Configure == nil {
		t.Error("Configure service is nil")
	}

	if client.Environment == nil {
		t.Error("Environment service is nil")
	}
}

func TestNewClient_WithOptions(t *testing.T) {
	client := NewClient(
		WithCLIPath("/custom/apollo-cli"),
		WithConfigPath("/custom/config.json"),
	)

	if client == nil {
		t.Fatal("NewClient() returned nil")
	}

	if client.Version == nil {
		t.Error("Version service is nil")
	}

	if client.Configure == nil {
		t.Error("Configure service is nil")
	}

	if client.Environment == nil {
		t.Error("Environment service is nil")
	}
}
