package adapter

import "context"

type SourceRef struct {
	ID        string
	Type      string
	NativeRef map[string]any
}

type FragmentRef struct {
	ID       string
	Key      string
	Selector map[string]any
}

type ReadResult struct {
	NativeRevision string
	Format         string
	Rendered       string
	MaskedPaths    []string
	PlainPaths     []string
}

type Draft struct {
	ExpectedNativeRevision string
	Format                 string
	Content                string
}

type Connector interface {
	Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error)
	ResolveSecret(ctx context.Context, source SourceRef, fragment FragmentRef, secretRef map[string]any) (string, error)
	Validate(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) error
	Backup(ctx context.Context, source SourceRef) (snapshotID string, err error)
	Apply(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) (newNativeRevision string, err error)
}

type Registry struct {
	connectors map[string]Connector
}

func NewRegistry(connectors map[string]Connector) *Registry {
	copied := make(map[string]Connector, len(connectors))
	for sourceType, connector := range connectors {
		copied[sourceType] = connector
	}
	return &Registry{connectors: copied}
}

func (r *Registry) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	if r == nil {
		return ReadResult{}, ErrConnectorUnavailable
	}
	connector := r.connectors[source.Type]
	if connector == nil {
		return ReadResult{}, ErrConnectorUnavailable
	}
	return connector.Read(ctx, source, fragment)
}

func (r *Registry) ResolveSecret(ctx context.Context, source SourceRef, fragment FragmentRef, secretRef map[string]any) (string, error) {
	connector, err := r.connector(source.Type)
	if err != nil {
		return "", err
	}
	return connector.ResolveSecret(ctx, source, fragment, secretRef)
}

func (r *Registry) Validate(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) error {
	connector, err := r.connector(source.Type)
	if err != nil {
		return err
	}
	return connector.Validate(ctx, source, fragment, draft)
}

func (r *Registry) Backup(ctx context.Context, source SourceRef) (string, error) {
	connector, err := r.connector(source.Type)
	if err != nil {
		return "", err
	}
	return connector.Backup(ctx, source)
}

func (r *Registry) Apply(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) (string, error) {
	connector, err := r.connector(source.Type)
	if err != nil {
		return "", err
	}
	return connector.Apply(ctx, source, fragment, draft)
}

func (r *Registry) connector(sourceType string) (Connector, error) {
	if r == nil {
		return nil, ErrConnectorUnavailable
	}
	connector := r.connectors[sourceType]
	if connector == nil {
		return nil, ErrConnectorUnavailable
	}
	return connector, nil
}
