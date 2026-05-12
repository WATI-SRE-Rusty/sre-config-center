package requests

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

const module10FakeEncryptionKeyRef = "module10-fake-key"

func finalizeSourceVersion(ctx context.Context, repo repository.VersionRepository, request db.Request, source db.Source, snapshotURI string, nativeRevision string) error {
	latest, err := repo.GetLatestSourceVersionForSource(ctx, source.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return ErrRepositoryUnavailable
	}
	versionNo := int64(1)
	parentVersionID := pgtype.Text{}
	if err == nil {
		versionNo = latest.VersionNo + 1
		parentVersionID = pgtype.Text{String: latest.ID, Valid: true}
	}
	snapshot, err := repo.CreateSnapshot(ctx, db.CreateSnapshotParams{
		ID:                        newID("snapshot"),
		SourceID:                  source.ID,
		StorageUri:                snapshotURI,
		ContentHash:               redactedContentHash(request.RedactedPayload, request.RedactedDiff),
		EncryptionKeyRef:          module10FakeEncryptionKeyRef,
		ContainsSensitiveMaterial: true,
		CreatedByRequestID:        nullableText(request.ID),
		CreatedAt:                 nullableTimestamptz(now()),
	})
	if err != nil {
		return ErrRepositoryUnavailable
	}
	created, err := repo.CreateSourceVersion(ctx, db.CreateSourceVersionParams{
		ID:              newID("source_version"),
		SourceID:        source.ID,
		VersionNo:       versionNo,
		ParentVersionID: parentVersionID,
		OriginRequestID: nullableText(request.ID),
		NativeRevision:  nativeRevision,
		SnapshotID:      nullableText(snapshot.ID),
		RedactedSummary: request.RedactedDiff,
		CreatedAt:       nullableTimestamptz(now()),
	})
	if err != nil {
		return ErrRepositoryUnavailable
	}
	if err := repo.SetSourceCurrentVersion(ctx, db.SetSourceCurrentVersionParams{
		ID:               source.ID,
		CurrentVersionID: nullableText(created.ID),
		UpdatedAt:        nullableTimestamptz(now()),
	}); err != nil {
		return ErrRepositoryUnavailable
	}
	return nil
}

func redactedContentHash(parts ...[]byte) string {
	hash := sha256.New()
	for _, part := range parts {
		_, _ = hash.Write(part)
	}
	return hex.EncodeToString(hash.Sum(nil))
}
