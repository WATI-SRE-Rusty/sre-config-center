package adapter

import "context"

type SecretManagerClient interface {
	AccessSecret(ctx context.Context, name string) (string, error)
	AddSecretVersion(ctx context.Context, name string, value string) (string, error)
	SecretRevision(ctx context.Context, name string) (string, error)
}

type MemorySecretClient struct {
	Values   map[string]string
	Revision map[string]string
}

func NewMemorySecretClient() *MemorySecretClient {
	return &MemorySecretClient{Values: map[string]string{}, Revision: map[string]string{}}
}

func (m *MemorySecretClient) AccessSecret(ctx context.Context, name string) (string, error) {
	value, ok := m.Values[name]
	if !ok {
		return "", ErrSecretNotFound
	}
	return value, nil
}

func (m *MemorySecretClient) AddSecretVersion(ctx context.Context, name string, value string) (string, error) {
	m.Values[name] = value
	m.Revision[name] = hashString("secretmanager", value)
	return m.Revision[name], nil
}

func (m *MemorySecretClient) SecretRevision(ctx context.Context, name string) (string, error) {
	if m.Revision[name] != "" {
		return m.Revision[name], nil
	}
	if _, ok := m.Values[name]; !ok {
		return "", ErrSecretNotFound
	}
	return hashString("secretmanager", m.Values[name]), nil
}

type SecretManagerConnector struct {
	Client SecretManagerClient
}

func (c *SecretManagerConnector) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	name, err := stringField(source.NativeRef, "secret")
	if err != nil {
		return ReadResult{}, err
	}
	rev, err := c.Client.SecretRevision(ctx, name)
	if err != nil {
		return ReadResult{}, err
	}
	return ReadResult{NativeRevision: rev, Format: "secret", Rendered: masked("secret"), MaskedPaths: []string{name}}, nil
}

func (c *SecretManagerConnector) ResolveSecret(ctx context.Context, source SourceRef, fragment FragmentRef, secretRef map[string]any) (string, error) {
	name := optionalStringField(secretRef, "secret")
	if name == "" {
		var err error
		name, err = stringField(source.NativeRef, "secret")
		if err != nil {
			return "", err
		}
	}
	return c.Client.AccessSecret(ctx, name)
}

func (c *SecretManagerConnector) Validate(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) error {
	current, err := c.Read(ctx, source, fragment)
	if err != nil {
		return err
	}
	if draft.ExpectedNativeRevision != "" && draft.ExpectedNativeRevision != current.NativeRevision {
		return ErrRevisionConflict
	}
	return nil
}

func (c *SecretManagerConnector) Backup(ctx context.Context, source SourceRef) (string, error) {
	name, err := stringField(source.NativeRef, "secret")
	if err != nil {
		return "", err
	}
	rev, err := c.Client.SecretRevision(ctx, name)
	if err != nil {
		return "", err
	}
	return "secret-manager-snapshot:" + rev, nil
}

func (c *SecretManagerConnector) Apply(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) (string, error) {
	name, err := stringField(source.NativeRef, "secret")
	if err != nil {
		return "", err
	}
	return c.Client.AddSecretVersion(ctx, name, draft.Content)
}
