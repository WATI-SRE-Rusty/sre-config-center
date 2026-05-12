package adapter

import (
	"context"
	"errors"
)

var ErrConnectorUnavailable = errors.New("connector unavailable")
var ErrReadResultNotFound = errors.New("read result not found")
var ErrSecretNotFound = errors.New("secret not found")

type MemoryConnector struct {
	Results             map[string]ReadResult
	Secrets             map[string]string
	ResolveSecretErr    error
	ValidateErr         error
	BackupSnapshotID    string
	BackupErr           error
	ApplyNativeRevision string
	ApplyErr            error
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

func (m *MemoryConnector) ResolveSecret(ctx context.Context, source SourceRef, fragment FragmentRef, secretRef map[string]any) (string, error) {
	if m == nil {
		return "", ErrConnectorUnavailable
	}
	if m.ResolveSecretErr != nil {
		return "", m.ResolveSecretErr
	}
	key := source.ID + "/" + fragment.ID
	if value, ok := m.Secrets[key]; ok {
		return value, nil
	}
	if value, ok := m.Secrets[source.ID]; ok {
		return value, nil
	}
	return "", ErrSecretNotFound
}

func (m *MemoryConnector) Validate(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) error {
	if m == nil {
		return ErrConnectorUnavailable
	}
	return m.ValidateErr
}

func (m *MemoryConnector) Backup(ctx context.Context, source SourceRef) (string, error) {
	if m == nil {
		return "", ErrConnectorUnavailable
	}
	if m.BackupErr != nil {
		return "", m.BackupErr
	}
	if m.BackupSnapshotID == "" {
		return "snapshot-memory", nil
	}
	return m.BackupSnapshotID, nil
}

func (m *MemoryConnector) Apply(ctx context.Context, source SourceRef, fragment FragmentRef, draft Draft) (string, error) {
	if m == nil {
		return "", ErrConnectorUnavailable
	}
	if m.ApplyErr != nil {
		return "", m.ApplyErr
	}
	if m.ApplyNativeRevision == "" {
		return "revision-memory", nil
	}
	return m.ApplyNativeRevision, nil
}
