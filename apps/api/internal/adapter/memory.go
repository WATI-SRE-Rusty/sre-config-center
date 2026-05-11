package adapter

import (
	"context"
	"errors"
)

var ErrConnectorUnavailable = errors.New("connector unavailable")
var ErrReadResultNotFound = errors.New("read result not found")

type MemoryConnector struct {
	Results map[string]ReadResult
}

func (m *MemoryConnector) Read(ctx context.Context, source SourceRef, fragment FragmentRef) (ReadResult, error) {
	key := source.ID + "/" + fragment.ID
	if m == nil || m.Results == nil {
		return ReadResult{}, ErrReadResultNotFound
	}
	result, ok := m.Results[key]
	if !ok {
		return ReadResult{}, ErrReadResultNotFound
	}
	return result, nil
}
