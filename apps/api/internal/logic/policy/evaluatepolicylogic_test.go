package policy

import (
	"context"
	"testing"

	"github.com/wati/config-center/apps/api/internal/config"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"
)

func TestEvaluatePolicyUsesDomainEvaluator(t *testing.T) {
	logic := NewEvaluatePolicyLogic(context.Background(), svc.NewServiceContext(config.Config{}))

	resp, err := logic.EvaluatePolicy(&types.PolicyEvaluateRequest{
		Action:      "edit_fragment",
		Service:     "whatsapp_inbox",
		Environment: "mt-dev-analytics",
	})
	if err != nil {
		t.Fatalf("EvaluatePolicy() error = %v", err)
	}
	if resp == nil {
		t.Fatalf("EvaluatePolicy() response is nil")
	}
	if resp.Decision != "request_required" {
		t.Fatalf("Decision = %q, want request_required", resp.Decision)
	}
	if resp.ActorRole != "dev" {
		t.Fatalf("ActorRole = %q, want dev", resp.ActorRole)
	}
	if resp.RequiredApproverRole != "tl_or_sre" {
		t.Fatalf("RequiredApproverRole = %q, want tl_or_sre", resp.RequiredApproverRole)
	}
	if resp.ApprovalRule != "non_qa_dev_dev_requires_tl_or_sre" {
		t.Fatalf("ApprovalRule = %q, want non_qa_dev_dev_requires_tl_or_sre", resp.ApprovalRule)
	}
	if resp.Reason == "" {
		t.Fatalf("Reason should be non-empty")
	}
}
