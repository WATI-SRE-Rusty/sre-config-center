package policy

type Input struct {
	ActorRole       Role
	Action          Action
	Stage           Stage
	IsQAEnvironment bool
	HasScopeAccess  bool
	RequestType      RequestType
}

type Output struct {
	Decision             Decision
	ActorRole            Role
	RequiredApproverRole string
	ApprovalRule         string
	Reason               string
}

func Evaluate(input Input) Output {
	if input.Action != ActionManageUsers && !input.HasScopeAccess {
		return denied(input, "Actor does not have access to this service and environment scope.")
	}

	switch input.Action {
	case ActionReadPlain:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Plain configuration reads are allowed within scope."}
	case ActionManageUsers:
		return manageUsers(input)
	case ActionApproveRequest:
		return approveRequest(input)
	case ActionDirectSecret:
		return directSecret(input)
	case ActionRequestSecret:
		return requestSecret(input)
	case ActionRestore:
		return restore(input)
	case ActionRotateSecret:
		return writeLike(input)
	case ActionEditFragment, ActionDirectApply:
		return writeLike(input)
	default:
		return denied(input, "Unsupported action.")
	}
}

func manageUsers(input Input) Output {
	if input.ActorRole == RoleAdmin || input.ActorRole == RoleSRE {
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Administrative role can manage users."}
	}
	return denied(input, "Only admin and SRE can manage users.")
}

func approveRequest(input Input) Output {
	switch input.ActorRole {
	case RoleTL, RoleEM, RoleSRE, RoleAdmin:
		return Output{Decision: DecisionApproveOnly, ActorRole: input.ActorRole, Reason: "Role can approve matching requests within scope."}
	default:
		return denied(input, "Role cannot approve requests.")
	}
}

func requestSecret(input Input) Output {
	if input.ActorRole == RoleDev {
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "tl_or_sre", ApprovalRule: "view_secret_requires_elevated_approval", Reason: "Dev users require approval before secret view."}
	}
	return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Elevated role can initiate the dedicated secret-view flow."}
}

func directSecret(input Input) Output {
	switch input.ActorRole {
	case RoleTL, RoleEM, RoleSRE, RoleAdmin:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Elevated role can use direct dedicated secret-view flow."}
	default:
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "tl_or_sre", ApprovalRule: "view_secret_requires_elevated_approval", Reason: "Default dev users require approval for secret view."}
	}
}

func restore(input Input) Output {
	if input.ActorRole == RoleSRE || input.ActorRole == RoleAdmin {
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "SRE or admin can execute restore within scope."}
	}
	if input.ActorRole == RoleTL || input.ActorRole == RoleEM {
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "sre", ApprovalRule: "restore_requires_sre", Reason: "Restore requires SRE approval."}
	}
	return denied(input, "Role cannot restore this scope.")
}

func writeLike(input Input) Output {
	if input.Stage == StageDev && input.IsQAEnvironment {
		return qaDevWrite(input)
	}
	if input.Stage == StageDev {
		return nonQADevWrite(input)
	}
	if input.Stage == StageStage || input.Stage == StageProd {
		return stageProdWrite(input)
	}
	return denied(input, "Unknown environment stage.")
}

func nonQADevWrite(input Input) Output {
	switch input.ActorRole {
	case RoleSRE, RoleAdmin, RoleTL, RoleEM:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "Elevated role can apply non-QA dev changes within scope."}
	case RoleDev, RoleQA:
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "tl_or_sre", ApprovalRule: "non_qa_dev_dev_requires_tl_or_sre", Reason: "Non-QA dev changes require TL or SRE approval."}
	default:
		return denied(input, "Role cannot edit non-QA dev scope.")
	}
}

func qaDevWrite(input Input) Output {
	switch input.ActorRole {
	case RoleSRE, RoleAdmin:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "SRE or admin can apply QA dev changes within scope."}
	case RoleQA:
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "sre", ApprovalRule: "qa_dev_requires_sre", Reason: "QA dev changes require SRE approval."}
	default:
		return denied(input, "Only QA and SRE can modify QA dev environments.")
	}
}

func stageProdWrite(input Input) Output {
	switch input.ActorRole {
	case RoleSRE, RoleAdmin:
		return Output{Decision: DecisionAllowed, ActorRole: input.ActorRole, Reason: "SRE or admin can apply stage/prod changes within scope."}
	case RoleTL, RoleEM:
		return Output{Decision: DecisionRequestRequired, ActorRole: input.ActorRole, RequiredApproverRole: "sre", ApprovalRule: "stage_prod_requires_sre", Reason: "Stage and prod changes require SRE approval."}
	default:
		return denied(input, "Only TL, EM, SRE, or admin can submit stage/prod changes.")
	}
}

func denied(input Input, reason string) Output {
	return Output{Decision: DecisionDenied, ActorRole: input.ActorRole, Reason: reason}
}
