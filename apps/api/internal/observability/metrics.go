package observability

import (
	"sync/atomic"
	"time"
)

type Metrics struct {
	startedAt      time.Time
	requestsTotal  atomic.Int64
	secretViews    atomic.Int64
	sourceVersions atomic.Int64
	restoreJobs    atomic.Int64
}

type Snapshot struct {
	UptimeSeconds       int64 `json:"uptime_seconds"`
	RequestsTotal       int64 `json:"requests_total"`
	SecretViewsTotal    int64 `json:"secret_views_total"`
	SourceVersionsTotal int64 `json:"source_versions_total"`
	RestoreJobsTotal    int64 `json:"restore_jobs_total"`
}

func NewMetrics(startedAt time.Time) *Metrics {
	if startedAt.IsZero() {
		startedAt = time.Now().UTC()
	}
	return &Metrics{startedAt: startedAt.UTC()}
}

func (m *Metrics) IncRequests() {
	if m != nil {
		m.requestsTotal.Add(1)
	}
}

func (m *Metrics) IncSecretViews() {
	if m != nil {
		m.secretViews.Add(1)
	}
}

func (m *Metrics) IncSourceVersions() {
	if m != nil {
		m.sourceVersions.Add(1)
	}
}

func (m *Metrics) IncRestoreJobs() {
	if m != nil {
		m.restoreJobs.Add(1)
	}
}

func (m *Metrics) Snapshot(now time.Time) Snapshot {
	if m == nil {
		return Snapshot{}
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return Snapshot{
		UptimeSeconds:       int64(now.UTC().Sub(m.startedAt).Seconds()),
		RequestsTotal:       m.requestsTotal.Load(),
		SecretViewsTotal:    m.secretViews.Load(),
		SourceVersionsTotal: m.sourceVersions.Load(),
		RestoreJobsTotal:    m.restoreJobs.Load(),
	}
}
