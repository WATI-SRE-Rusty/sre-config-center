package health

import (
	"context"
	"testing"
	"time"

	"github.com/wati/config-center/apps/api/internal/observability"
	"github.com/wati/config-center/apps/api/internal/svc"
)

func TestLiveAndReadyHealthWithoutDatabase(t *testing.T) {
	svcCtx := &svc.ServiceContext{Metrics: observability.NewMetrics(testTime())}

	live, err := NewLiveHealthLogic(context.Background(), svcCtx).LiveHealth()
	if err != nil {
		t.Fatalf("LiveHealth() error = %v", err)
	}
	if live.Status != "ok" || live.Checks["process"] != "ok" {
		t.Fatalf("LiveHealth() = %+v, want ok", live)
	}
	ready, err := NewReadyHealthLogic(context.Background(), svcCtx).ReadyHealth()
	if err != nil {
		t.Fatalf("ReadyHealth() error = %v", err)
	}
	if ready.Status != "ok" || ready.Checks["database"] != "skipped" {
		t.Fatalf("ReadyHealth() = %+v, want ok with skipped database", ready)
	}
}

func TestGetMetrics(t *testing.T) {
	metrics := observability.NewMetrics(testTime())
	metrics.IncRequests()
	svcCtx := &svc.ServiceContext{Metrics: metrics}

	got, err := NewGetMetricsLogic(context.Background(), svcCtx).GetMetrics()

	if err != nil {
		t.Fatalf("GetMetrics() error = %v", err)
	}
	if got.RequestsTotal != 1 {
		t.Fatalf("GetMetrics() = %+v, want request counter", got)
	}
}

func testTime() time.Time {
	return time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
}
