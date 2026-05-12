package adapter

import (
	"context"
	"fmt"
)

type CloudRunClient interface {
	GetEnv(ctx context.Context, service string) (map[string]string, string, error)
	SetEnv(ctx context.Context, service string, env map[string]string) (string, error)
	GetSecretEnv(ctx context.Context, service string) (map[string]string, string, error)
	SetSecretEnv(ctx context.Context, service string, bindings map[string]string) (string, error)
}

type MemoryCloudRunClient struct {
	Env       map[string]map[string]string
	SecretEnv map[string]map[string]string
	Revision  map[string]string
}

func NewMemoryCloudRunClient() *MemoryCloudRunClient {
	return &MemoryCloudRunClient{Env: map[string]map[string]string{}, SecretEnv: map[string]map[string]string{}, Revision: map[string]string{}}
}

func (m *MemoryCloudRunClient) GetEnv(ctx context.Context, service string) (map[string]string, string, error) {
	return copyMap(m.Env[service]), m.revision(service), nil
}

func (m *MemoryCloudRunClient) SetEnv(ctx context.Context, service string, env map[string]string) (string, error) {
	m.Env[service] = copyMap(env)
	m.Revision[service] = hashString("cloudrun", stableJSON(env))
	return m.Revision[service], nil
}

func (m *MemoryCloudRunClient) GetSecretEnv(ctx context.Context, service string) (map[string]string, string, error) {
	return copyMap(m.SecretEnv[service]), m.revision(service), nil
}

func (m *MemoryCloudRunClient) SetSecretEnv(ctx context.Context, service string, bindings map[string]string) (string, error) {
	m.SecretEnv[service] = copyMap(bindings)
	m.Revision[service] = hashString("cloudrun", stableJSON(bindings))
	return m.Revision[service], nil
}

func (m *MemoryCloudRunClient) revision(service string) string {
	if m.Revision[service] == "" {
		return "cloudrun:initial"
	}
	return m.Revision[service]
}

type CloudRunEnvsConnector struct {
	Client CloudRunClient
}

func (c *CloudRunEnvsConnector) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	service, err := stringField(source.NativeRef, "service")
	if err != nil {
		return ReadResult{}, err
	}
	env, rev, err := c.Client.GetEnv(ctx, service)
	if err != nil {
		return ReadResult{}, err
	}
	return ReadResult{NativeRevision: rev, Format: "env_table", Rendered: stableJSON(selectKeys(env, stringSliceField(fragment.Selector, "keys"))), PlainPaths: stringSliceField(fragment.Selector, "keys")}, nil
}

func (c *CloudRunEnvsConnector) ResolveSecret(ctx context.Context, source SourceRef, fragment FragmentRef, secretRef map[string]any) (string, error) {
	return "", ErrSecretNotFound
}

func (c *CloudRunEnvsConnector) Validate(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) error {
	current, err := c.Read(ctx, source, fragment)
	if err != nil {
		return err
	}
	if draft.ExpectedNativeRevision != "" && draft.ExpectedNativeRevision != current.NativeRevision {
		return ErrRevisionConflict
	}
	_, err = parseStringMap(draft.Content)
	return err
}

func (c *CloudRunEnvsConnector) Backup(ctx context.Context, source SourceRef) (string, error) {
	service, err := stringField(source.NativeRef, "service")
	if err != nil {
		return "", err
	}
	env, _, err := c.Client.GetEnv(ctx, service)
	if err != nil {
		return "", err
	}
	return hashString("cloudrun-envs-snapshot", stableJSON(env)), nil
}

func (c *CloudRunEnvsConnector) Apply(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) (string, error) {
	service, err := stringField(source.NativeRef, "service")
	if err != nil {
		return "", err
	}
	env, _, err := c.Client.GetEnv(ctx, service)
	if err != nil {
		return "", err
	}
	patch, err := parseStringMap(draft.Content)
	if err != nil {
		return "", err
	}
	for _, key := range stringSliceField(fragment.Selector, "keys") {
		if value, ok := patch[key]; ok {
			env[key] = value
		}
	}
	return c.Client.SetEnv(ctx, service, env)
}

type CloudRunSecretEnvConnector struct {
	CloudRun CloudRunClient
	Secrets  SecretManagerClient
}

func (c *CloudRunSecretEnvConnector) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	service, err := stringField(source.NativeRef, "service")
	if err != nil {
		return ReadResult{}, err
	}
	bindings, rev, err := c.CloudRun.GetSecretEnv(ctx, service)
	if err != nil {
		return ReadResult{}, err
	}
	selected := selectKeys(bindings, stringSliceField(fragment.Selector, "keys"))
	for key := range selected {
		selected[key] = masked(selected[key])
	}
	return ReadResult{NativeRevision: rev, Format: "env_secret_table", Rendered: stableJSON(selected), MaskedPaths: stringSliceField(fragment.Selector, "keys")}, nil
}

func (c *CloudRunSecretEnvConnector) ResolveSecret(ctx context.Context, source SourceRef, fragment FragmentRef, secretRef map[string]any) (string, error) {
	name, err := stringField(secretRef, "secret")
	if err != nil {
		return "", err
	}
	return c.Secrets.AccessSecret(ctx, name)
}

func (c *CloudRunSecretEnvConnector) Validate(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) error {
	current, err := c.Read(ctx, source, fragment)
	if err != nil {
		return err
	}
	if draft.ExpectedNativeRevision != "" && draft.ExpectedNativeRevision != current.NativeRevision {
		return ErrRevisionConflict
	}
	_, err = parseStringMap(draft.Content)
	return err
}

func (c *CloudRunSecretEnvConnector) Backup(ctx context.Context, source SourceRef) (string, error) {
	service, err := stringField(source.NativeRef, "service")
	if err != nil {
		return "", err
	}
	bindings, _, err := c.CloudRun.GetSecretEnv(ctx, service)
	if err != nil {
		return "", err
	}
	return hashString("cloudrun-secret-env-snapshot", stableJSON(bindings)), nil
}

func (c *CloudRunSecretEnvConnector) Apply(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) (string, error) {
	service, err := stringField(source.NativeRef, "service")
	if err != nil {
		return "", err
	}
	bindings, _, err := c.CloudRun.GetSecretEnv(ctx, service)
	if err != nil {
		return "", err
	}
	patch, err := parseStringMap(draft.Content)
	if err != nil {
		return "", err
	}
	for _, key := range stringSliceField(fragment.Selector, "keys") {
		if value, ok := patch[key]; ok {
			bindings[key] = value
		}
	}
	return c.CloudRun.SetSecretEnv(ctx, service, bindings)
}

func selectKeys(values map[string]string, keys []string) map[string]string {
	if len(keys) == 0 {
		return copyMap(values)
	}
	out := map[string]string{}
	for _, key := range keys {
		if value, ok := values[key]; ok {
			out[key] = value
		}
	}
	return out
}

func copyMap(in map[string]string) map[string]string {
	out := map[string]string{}
	for key, value := range in {
		out[key] = value
	}
	return out
}

func requireClient(name string, ok bool) error {
	if !ok {
		return fmt.Errorf("%w: missing %s client", ErrConnectorUnavailable, name)
	}
	return nil
}
