package policy

import "testing"

func TestEvaluateNonQADevRules(t *testing.T) {
	tests := []policyCase{
		{
			name: "dev edit requires request and tl or sre approval",
			in:   Input{ActorRole: RoleDev, Action: ActionEditFragment, Stage: StageDev, IsQAEnvironment: false, HasScopeAccess: true},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleDev, RequiredApproverRole: "tl_or_sre", ApprovalRule: "non_qa_dev_dev_requires_tl_or_sre"},
		},
		{
			name: "tl direct apply allowed",
			in:   Input{ActorRole: RoleTL, Action: ActionDirectApply, Stage: StageDev, IsQAEnvironment: false, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleTL},
		},
		{
			name: "em direct apply allowed",
			in:   Input{ActorRole: RoleEM, Action: ActionDirectApply, Stage: StageDev, IsQAEnvironment: false, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleEM},
		},
		{
			name: "sre direct apply allowed",
			in:   Input{ActorRole: RoleSRE, Action: ActionDirectApply, Stage: StageDev, IsQAEnvironment: false, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleSRE},
		},
	}

	assertPolicyOutputs(t, tests)
}

func TestEvaluateQADevRules(t *testing.T) {
	tests := []policyCase{
		{
			name: "dev denied in qa environment",
			in:   Input{ActorRole: RoleDev, Action: ActionEditFragment, Stage: StageDev, IsQAEnvironment: true, HasScopeAccess: true},
			want: Output{Decision: DecisionDenied, ActorRole: RoleDev},
		},
		{
			name: "qa change requires sre approval",
			in:   Input{ActorRole: RoleQA, Action: ActionEditFragment, Stage: StageDev, IsQAEnvironment: true, HasScopeAccess: true},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleQA, RequiredApproverRole: "sre", ApprovalRule: "qa_dev_requires_sre"},
		},
		{
			name: "sre direct apply allowed",
			in:   Input{ActorRole: RoleSRE, Action: ActionDirectApply, Stage: StageDev, IsQAEnvironment: true, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleSRE},
		},
	}

	assertPolicyOutputs(t, tests)
}

func TestEvaluateStageAndProdRules(t *testing.T) {
	tests := []policyCase{
		{
			name: "dev denied in prod",
			in:   Input{ActorRole: RoleDev, Action: ActionEditFragment, Stage: StageProd, HasScopeAccess: true},
			want: Output{Decision: DecisionDenied, ActorRole: RoleDev},
		},
		{
			name: "tl prod change requires sre approval",
			in:   Input{ActorRole: RoleTL, Action: ActionEditFragment, Stage: StageProd, HasScopeAccess: true},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleTL, RequiredApproverRole: "sre", ApprovalRule: "stage_prod_requires_sre"},
		},
		{
			name: "em stage change requires sre approval",
			in:   Input{ActorRole: RoleEM, Action: ActionEditFragment, Stage: StageStage, HasScopeAccess: true},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleEM, RequiredApproverRole: "sre", ApprovalRule: "stage_prod_requires_sre"},
		},
		{
			name: "sre prod direct apply allowed",
			in:   Input{ActorRole: RoleSRE, Action: ActionDirectApply, Stage: StageProd, HasScopeAccess: true},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleSRE},
		},
	}

	assertPolicyOutputs(t, tests)
}

func TestEvaluateSecretViewAndRestoreRules(t *testing.T) {
	tests := []policyCase{
		{
			name: "dev secret view requires request",
			in:   Input{ActorRole: RoleDev, Action: ActionDirectSecret, Stage: StageDev, HasScopeAccess: true, RequestType: RequestTypeViewSecret},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleDev, RequiredApproverRole: "tl_or_sre", ApprovalRule: "view_secret_requires_elevated_approval"},
		},
		{
			name: "tl direct secret flow allowed",
			in:   Input{ActorRole: RoleTL, Action: ActionDirectSecret, Stage: StageDev, HasScopeAccess: true, RequestType: RequestTypeViewSecret},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleTL},
		},
		{
			name: "restore requires sre approval for tl",
			in:   Input{ActorRole: RoleTL, Action: ActionRestore, Stage: StageProd, HasScopeAccess: true, RequestType: RequestTypeRestore},
			want: Output{Decision: DecisionRequestRequired, ActorRole: RoleTL, RequiredApproverRole: "sre", ApprovalRule: "restore_requires_sre"},
		},
		{
			name: "sre restore allowed",
			in:   Input{ActorRole: RoleSRE, Action: ActionRestore, Stage: StageProd, HasScopeAccess: true, RequestType: RequestTypeRestore},
			want: Output{Decision: DecisionAllowed, ActorRole: RoleSRE},
		},
	}

	assertPolicyOutputs(t, tests)
}

func TestEvaluateRequiresScopeAccess(t *testing.T) {
	got := Evaluate(Input{ActorRole: RoleSRE, Action: ActionDirectApply, Stage: StageDev, HasScopeAccess: false})
	if got.Decision != DecisionDenied {
		t.Fatalf("Evaluate() decision = %q, want denied", got.Decision)
	}
}

type policyCase struct {
	name string
	in   Input
	want Output
}

func assertPolicyOutputs(t *testing.T, tests []policyCase) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Evaluate(tt.in)
			if got.Decision != tt.want.Decision ||
				got.ActorRole != tt.want.ActorRole ||
				got.RequiredApproverRole != tt.want.RequiredApproverRole ||
				got.ApprovalRule != tt.want.ApprovalRule {
				t.Fatalf("Evaluate() = %+v, want %+v", got, tt.want)
			}
			if got.Reason == "" {
				t.Fatalf("Evaluate() reason should be non-empty")
			}
		})
	}
}
