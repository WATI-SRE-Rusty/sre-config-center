package adapter

import (
	"context"
	"os"
)

type NFSFileConnector struct {
	DefaultRoot string
}

func (c *NFSFileConnector) path(source SourceRef) (string, error) {
	root := optionalStringField(source.NativeRef, "root")
	if root == "" {
		root = c.DefaultRoot
	}
	rel, err := stringField(source.NativeRef, "path")
	if err != nil {
		return "", err
	}
	return safePath(root, rel)
}

func (c *NFSFileConnector) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	path, err := c.path(source)
	if err != nil {
		return ReadResult{}, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return ReadResult{}, err
	}
	info, _ := os.Stat(path)
	rendered := string(raw)
	if optionalStringField(fragment.Selector, "sensitivity") == "secret" {
		rendered = masked(rendered)
	}
	return ReadResult{NativeRevision: fileRevision("nfs", raw, info), Format: "file", Rendered: rendered, PlainPaths: []string{path}}, nil
}

func (c *NFSFileConnector) ResolveSecret(ctx context.Context, source SourceRef, fragment FragmentRef, secretRef map[string]any) (string, error) {
	path, err := c.path(source)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	return string(raw), err
}

func (c *NFSFileConnector) Validate(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) error {
	current, err := c.Read(ctx, source, fragment)
	if err != nil {
		return err
	}
	if draft.ExpectedNativeRevision != "" && draft.ExpectedNativeRevision != current.NativeRevision {
		return ErrRevisionConflict
	}
	return nil
}

func (c *NFSFileConnector) Backup(ctx context.Context, source SourceRef) (string, error) {
	path, err := c.path(source)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return hashString("nfs-snapshot", string(raw)), nil
}

func (c *NFSFileConnector) Apply(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) (string, error) {
	path, err := c.path(source)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(draft.Content), 0o600); err != nil {
		return "", err
	}
	info, _ := os.Stat(path)
	return fileRevision("nfs", []byte(draft.Content), info), nil
}
