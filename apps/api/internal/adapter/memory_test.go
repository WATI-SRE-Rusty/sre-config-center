package adapter

import (
	"context"
	"errors"
	"testing"
)

func TestRegistryReadDelegatesBySourceType(t *testing.T) {
	registry := NewRegistry(map[string]Connector{
		"cloud_run_envs": &MemoryConnector{Results: map[string]ReadResult{
			"src-env/frag-envs": {
				NativeRevision: "rev-001",
				Format:         "env_table",
				Rendered:       "LOG_LEVEL=info",
				PlainPaths:     []string{"LOG_LEVEL"},
			},
		}},
	})

	got, err := registry.Read(context.Background(), SourceRef{ID: "src-env", Type: "cloud_run_envs"}, FragmentRef{ID: "frag-envs"})

	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if got.NativeRevision != "rev-001" || got.Rendered != "LOG_LEVEL=info" {
		t.Fatalf("Read() = %+v, want registered read result", got)
	}
}

func TestRegistryReadReturnsUnavailableForMissingConnector(t *testing.T) {
	registry := NewRegistry(map[string]Connector{})

	_, err := registry.Read(context.Background(), SourceRef{ID: "src-secret", Type: "kubernetes_secret"}, FragmentRef{ID: "frag-secret"})

	if !errors.Is(err, ErrConnectorUnavailable) {
		t.Fatalf("Read() error = %v, want %v", err, ErrConnectorUnavailable)
	}
}

func TestMemoryConnectorReturnsNotFoundForMissingResult(t *testing.T) {
	connector := &MemoryConnector{Results: map[string]ReadResult{}}

	_, err := connector.Read(context.Background(), SourceRef{ID: "src"}, FragmentRef{ID: "frag"})

	if !errors.Is(err, ErrReadResultNotFound) {
		t.Fatalf("Read() error = %v, want %v", err, ErrReadResultNotFound)
	}
}
