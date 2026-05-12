package adapter

import "context"

type KubernetesSecretClient interface {
	GetSecret(ctx context.Context, namespace string, name string) (map[string]string, string, error)
	UpdateSecret(ctx context.Context, namespace string, name string, values map[string]string) (string, error)
}

type MemoryKubernetesSecretClient struct {
	Values   map[string]map[string]string
	Revision map[string]string
}

func NewMemoryKubernetesSecretClient() *MemoryKubernetesSecretClient {
	return &MemoryKubernetesSecretClient{Values: map[string]map[string]string{}, Revision: map[string]string{}}
}

func (m *MemoryKubernetesSecretClient) GetSecret(ctx context.Context, namespace string, name string) (map[string]string, string, error) {
	key := namespace + "/" + name
	return copyMap(m.Values[key]), m.revision(key), nil
}

func (m *MemoryKubernetesSecretClient) UpdateSecret(ctx context.Context, namespace string, name string, values map[string]string) (string, error) {
	key := namespace + "/" + name
	m.Values[key] = copyMap(values)
	m.Revision[key] = hashString("kubernetes", stableJSON(values))
	return m.Revision[key], nil
}

func (m *MemoryKubernetesSecretClient) revision(key string) string {
	if m.Revision[key] != "" {
		return m.Revision[key]
	}
	return hashString("kubernetes", stableJSON(m.Values[key]))
}

type KubernetesSecretConnector struct {
	Client KubernetesSecretClient
}

func (c *KubernetesSecretConnector) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	namespace, name, err := kubeRef(source)
	if err != nil {
		return ReadResult{}, err
	}
	values, rev, err := c.Client.GetSecret(ctx, namespace, name)
	if err != nil {
		return ReadResult{}, err
	}
	selected := selectKeys(values, stringSliceField(fragment.Selector, "keys"))
	for key := range selected {
		selected[key] = masked(selected[key])
	}
	return ReadResult{NativeRevision: rev, Format: "kubernetes_secret", Rendered: stableJSON(selected), MaskedPaths: stringSliceField(fragment.Selector, "keys")}, nil
}

func (c *KubernetesSecretConnector) ResolveSecret(ctx context.Context, source SourceRef, fragment FragmentRef, secretRef map[string]any) (string, error) {
	namespace, name, err := kubeRef(source)
	if err != nil {
		return "", err
	}
	key, err := stringField(secretRef, "key")
	if err != nil {
		key, err = stringField(fragment.Selector, "key")
		if err != nil {
			return "", err
		}
	}
	values, _, err := c.Client.GetSecret(ctx, namespace, name)
	if err != nil {
		return "", err
	}
	value, ok := values[key]
	if !ok {
		return "", ErrSecretNotFound
	}
	return value, nil
}

func (c *KubernetesSecretConnector) Validate(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) error {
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

func (c *KubernetesSecretConnector) Backup(ctx context.Context, source SourceRef) (string, error) {
	namespace, name, err := kubeRef(source)
	if err != nil {
		return "", err
	}
	values, _, err := c.Client.GetSecret(ctx, namespace, name)
	if err != nil {
		return "", err
	}
	return hashString("kubernetes-secret-snapshot", stableJSON(values)), nil
}

func (c *KubernetesSecretConnector) Apply(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) (string, error) {
	namespace, name, err := kubeRef(source)
	if err != nil {
		return "", err
	}
	values, _, err := c.Client.GetSecret(ctx, namespace, name)
	if err != nil {
		return "", err
	}
	patch, err := parseStringMap(draft.Content)
	if err != nil {
		return "", err
	}
	for _, key := range stringSliceField(fragment.Selector, "keys") {
		if value, ok := patch[key]; ok {
			values[key] = value
		}
	}
	return c.Client.UpdateSecret(ctx, namespace, name, values)
}

func kubeRef(source SourceRef) (string, string, error) {
	namespace, err := stringField(source.NativeRef, "namespace")
	if err != nil {
		return "", "", err
	}
	name, err := stringField(source.NativeRef, "name")
	if err != nil {
		return "", "", err
	}
	return namespace, name, nil
}
