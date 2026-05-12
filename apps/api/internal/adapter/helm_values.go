package adapter

import (
	"context"
	"os"
)

type HelmValuesConnector struct{}

func (c *HelmValuesConnector) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	path, err := stringField(source.NativeRef, "path")
	if err != nil {
		return ReadResult{}, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return ReadResult{}, err
	}
	info, _ := os.Stat(path)
	values, err := parseStringMap(string(raw))
	if err != nil {
		return ReadResult{}, err
	}
	key, err := stringField(fragment.Selector, "path")
	if err != nil {
		return ReadResult{}, err
	}
	return ReadResult{
		NativeRevision: fileRevision("helm", raw, info),
		Format:         "helm_values",
		Rendered:       key + ": " + values[key],
		PlainPaths:     []string{key},
	}, nil
}

func (c *HelmValuesConnector) ResolveSecret(ctx context.Context, source SourceRef, fragment FragmentRef, secretRef map[string]any) (string, error) {
	result, err := c.Read(ctx, source, fragment)
	if err != nil {
		return "", err
	}
	return result.Rendered, nil
}

func (c *HelmValuesConnector) Validate(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) error {
	if draft.ExpectedNativeRevision == "" {
		return nil
	}
	current, err := c.Read(ctx, source, fragment)
	if err != nil {
		return err
	}
	if current.NativeRevision != draft.ExpectedNativeRevision {
		return ErrRevisionConflict
	}
	_, err = parseStringMap(draft.Content)
	return err
}

func (c *HelmValuesConnector) Backup(ctx context.Context, source SourceRef) (string, error) {
	path, err := stringField(source.NativeRef, "path")
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return hashString("helm-snapshot", string(raw)), nil
}

func (c *HelmValuesConnector) Apply(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) (string, error) {
	path, err := stringField(source.NativeRef, "path")
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	values, err := parseStringMap(string(raw))
	if err != nil {
		return "", err
	}
	patch, err := parseStringMap(draft.Content)
	if err != nil {
		return "", err
	}
	key, err := stringField(fragment.Selector, "path")
	if err != nil {
		return "", err
	}
	if value, ok := patch[key]; ok {
		values[key] = value
	}
	rendered := renderStringMap(values)
	if err := os.WriteFile(path, []byte(rendered), 0o600); err != nil {
		return "", err
	}
	info, _ := os.Stat(path)
	return fileRevision("helm", []byte(rendered), info), nil
}
