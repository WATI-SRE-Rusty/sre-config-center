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

type Connector interface {
	Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error)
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
