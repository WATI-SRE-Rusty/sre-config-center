package observability

import (
	"testing"
	"time"
)

func TestRedactMapRemovesSensitiveKeysAndSecretRefs(t *testing.T) {
	input := map[string]any{
		"request_id": "req-001",
		"token":      "raw-token",
		"nested": map[string]any{
			"secret_ref": "projects/p/secrets/db",
		},
	}

	got := RedactMap(input)

	if ContainsSensitivePlaintext(got) {
		t.Fatalf("redacted map still contains sensitive plaintext: %+v", got)
	}
	if got["request_id"] != "req-001" || got["token"] != "[REDACTED]" {
		t.Fatalf("redacted map = %+v, want safe metadata preserved and token redacted", got)
	}
}

func TestMetricsSnapshot(t *testing.T) {
	started := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	metrics := NewMetrics(started)
	metrics.IncRequests()
	metrics.IncSecretViews()
	metrics.IncSourceVersions()
	metrics.IncRestoreJobs()

	got := metrics.Snapshot(started.Add(2 * time.Minute))

	if got.UptimeSeconds != 120 || got.RequestsTotal != 1 || got.SecretViewsTotal != 1 || got.SourceVersionsTotal != 1 || got.RestoreJobsTotal != 1 {
		t.Fatalf("Snapshot() = %+v, want counters and uptime", got)
	}
}
