package adapter

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeRegistryRegistersAllSourceTypes(t *testing.T) {
	registry := NewNativeRegistry(NativeConfig{Enabled: true})
	for _, sourceType := range []string{"helm_values", "cloud_run_envs", "cloud_run_envs_secret", "secret_manager_secret", "kubernetes_secret", "nfs_file"} {
		if _, err := registry.connector(sourceType); err != nil {
			t.Fatalf("connector(%q) error = %v", sourceType, err)
		}
	}
}

func TestNativeRegistryFailsClosedForExternalClients(t *testing.T) {
	ctx := context.Background()
	registry := NewNativeRegistry(NativeConfig{Enabled: true})
	for _, sourceType := range []string{"cloud_run_envs", "cloud_run_envs_secret", "secret_manager_secret", "kubernetes_secret"} {
		_, err := registry.Read(ctx, SourceRef{Type: sourceType}, FragmentRef{})
		if !errors.Is(err, ErrConnectorUnavailable) {
			t.Fatalf("Read(%q) error = %v, want %v", sourceType, err, ErrConnectorUnavailable)
		}
	}
}

func TestNativeRegistryUsesInjectedClients(t *testing.T) {
	ctx := context.Background()
	cloudRun := NewMemoryCloudRunClient()
	cloudRun.Env["svc"] = map[string]string{"LOG_LEVEL": "info"}
	registry := NewNativeRegistry(NativeConfig{
		Enabled: true,
		Clients: NativeClients{
			CloudRun: cloudRun,
		},
	})
	read, err := registry.Read(ctx, SourceRef{Type: "cloud_run_envs", NativeRef: map[string]any{"service": "svc"}}, FragmentRef{Selector: map[string]any{"keys": []any{"LOG_LEVEL"}}})
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if !strings.Contains(read.Rendered, "LOG_LEVEL") {
		t.Fatalf("Read() = %+v, want injected cloud run client data", read)
	}
}

func TestHelmValuesReadApplyAndRevisionConflict(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "values.yaml")
	if err := os.WriteFile(path, []byte("LOG_LEVEL: info\nREPLICAS: 2"), 0o600); err != nil {
		t.Fatal(err)
	}
	connector := &HelmValuesConnector{}
	source := SourceRef{ID: "src", Type: "helm_values", NativeRef: map[string]any{"path": path}}
	fragment := FragmentRef{ID: "frag", Selector: map[string]any{"path": "LOG_LEVEL"}}

	read, err := connector.Read(ctx, source, fragment)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if read.Rendered != "LOG_LEVEL: info" || !strings.HasPrefix(read.NativeRevision, "helm:") {
		t.Fatalf("Read() = %+v, want selected value and helm revision", read)
	}
	if err := connector.Validate(ctx, source, fragment, Draft{ExpectedNativeRevision: "stale", Content: "LOG_LEVEL: debug"}); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("Validate() error = %v, want revision conflict", err)
	}
	revision, err := connector.Apply(ctx, source, fragment, Draft{Content: "LOG_LEVEL: debug"})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if !strings.HasPrefix(revision, "helm:") {
		t.Fatalf("revision = %q, want helm revision", revision)
	}
	updated, _ := os.ReadFile(path)
	if !strings.Contains(string(updated), "LOG_LEVEL: debug") || !strings.Contains(string(updated), "REPLICAS: 2") {
		t.Fatalf("updated file = %q, want selected update preserving unrelated key", string(updated))
	}
}

func TestCloudRunAdaptersReadMaskResolveAndApply(t *testing.T) {
	ctx := context.Background()
	cloudRun := NewMemoryCloudRunClient()
	cloudRun.Env["svc"] = map[string]string{"LOG_LEVEL": "info", "KEEP": "yes"}
	cloudRun.SecretEnv["svc"] = map[string]string{"DB_PASSWORD": "projects/p/secrets/db"}
	secrets := NewMemorySecretClient()
	secrets.Values["projects/p/secrets/db"] = "plain-db-password"

	envs := &CloudRunEnvsConnector{Client: cloudRun}
	source := SourceRef{ID: "src", Type: "cloud_run_envs", NativeRef: map[string]any{"service": "svc"}}
	fragment := FragmentRef{ID: "frag", Selector: map[string]any{"keys": []any{"LOG_LEVEL"}}}
	read, err := envs.Read(ctx, source, fragment)
	if err != nil {
		t.Fatalf("Read envs error = %v", err)
	}
	if !strings.Contains(read.Rendered, "LOG_LEVEL") || strings.Contains(read.Rendered, "KEEP") {
		t.Fatalf("env read = %q, want selected keys only", read.Rendered)
	}
	if _, err := envs.Apply(ctx, source, fragment, Draft{Content: `{"LOG_LEVEL":"debug"}`}); err != nil {
		t.Fatalf("Apply envs error = %v", err)
	}
	if cloudRun.Env["svc"]["LOG_LEVEL"] != "debug" || cloudRun.Env["svc"]["KEEP"] != "yes" {
		t.Fatalf("env map = %+v, want selected update", cloudRun.Env["svc"])
	}

	secretEnv := &CloudRunSecretEnvConnector{CloudRun: cloudRun, Secrets: secrets}
	secretRead, err := secretEnv.Read(ctx, SourceRef{ID: "src", Type: "cloud_run_envs_secret", NativeRef: map[string]any{"service": "svc"}}, FragmentRef{ID: "frag", Selector: map[string]any{"keys": []any{"DB_PASSWORD"}}})
	if err != nil {
		t.Fatalf("Read secret env error = %v", err)
	}
	if strings.Contains(secretRead.Rendered, "projects/p/secrets/db") || !strings.Contains(secretRead.Rendered, "******") {
		t.Fatalf("secret env read = %q, want masked binding", secretRead.Rendered)
	}
	plain, err := secretEnv.ResolveSecret(ctx, source, fragment, map[string]any{"secret": "projects/p/secrets/db"})
	if err != nil || plain != "plain-db-password" {
		t.Fatalf("ResolveSecret() = %q, %v", plain, err)
	}
}

func TestSecretManagerReadResolveAndApply(t *testing.T) {
	ctx := context.Background()
	client := NewMemorySecretClient()
	client.Values["projects/p/secrets/api"] = "old"
	connector := &SecretManagerConnector{Client: client}
	source := SourceRef{ID: "src", Type: "secret_manager_secret", NativeRef: map[string]any{"secret": "projects/p/secrets/api"}}

	read, err := connector.Read(ctx, source, FragmentRef{ID: "frag"})
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if read.Rendered != "******" {
		t.Fatalf("Rendered = %q, want masked", read.Rendered)
	}
	if _, err := connector.Apply(ctx, source, FragmentRef{ID: "frag"}, Draft{Content: "new"}); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	plain, err := connector.ResolveSecret(ctx, source, FragmentRef{ID: "frag"}, nil)
	if err != nil || plain != "new" {
		t.Fatalf("ResolveSecret() = %q, %v", plain, err)
	}
}

func TestKubernetesSecretReadResolveAndApply(t *testing.T) {
	ctx := context.Background()
	client := NewMemoryKubernetesSecretClient()
	client.Values["default/app"] = map[string]string{"password": "old", "keep": "yes"}
	connector := &KubernetesSecretConnector{Client: client}
	source := SourceRef{ID: "src", Type: "kubernetes_secret", NativeRef: map[string]any{"namespace": "default", "name": "app"}}
	fragment := FragmentRef{ID: "frag", Selector: map[string]any{"keys": []any{"password"}, "key": "password"}}

	read, err := connector.Read(ctx, source, fragment)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if strings.Contains(read.Rendered, "old") || !strings.Contains(read.Rendered, "******") {
		t.Fatalf("Read() = %q, want masked", read.Rendered)
	}
	if _, err := connector.Apply(ctx, source, fragment, Draft{Content: `{"password":"new"}`}); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	plain, err := connector.ResolveSecret(ctx, source, fragment, map[string]any{"key": "password"})
	if err != nil || plain != "new" || client.Values["default/app"]["keep"] != "yes" {
		t.Fatalf("secret values = %+v plain=%q err=%v", client.Values["default/app"], plain, err)
	}
}

func TestNFSFileReadApplyAndPathTraversal(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "config.txt"), []byte("plain"), 0o600); err != nil {
		t.Fatal(err)
	}
	connector := &NFSFileConnector{DefaultRoot: root}
	source := SourceRef{ID: "src", Type: "nfs_file", NativeRef: map[string]any{"path": "config.txt"}}
	read, err := connector.Read(ctx, source, FragmentRef{ID: "frag"})
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if read.Rendered != "plain" || !strings.HasPrefix(read.NativeRevision, "nfs:") {
		t.Fatalf("Read() = %+v, want file content and nfs revision", read)
	}
	if _, err := connector.Apply(ctx, source, FragmentRef{ID: "frag"}, Draft{Content: "updated"}); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	raw, _ := os.ReadFile(filepath.Join(root, "config.txt"))
	if string(raw) != "updated" {
		t.Fatalf("file = %q, want updated", string(raw))
	}
	_, err = connector.Read(ctx, SourceRef{NativeRef: map[string]any{"root": root, "path": "../escape"}}, FragmentRef{})
	if !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("path traversal error = %v, want invalid reference", err)
	}
}
