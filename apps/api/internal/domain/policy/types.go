package policy

type Role string

const (
	RoleDev   Role = "dev"
	RoleQA    Role = "qa"
	RoleTL    Role = "tl"
	RoleEM    Role = "em"
	RoleSRE   Role = "sre"
	RoleAdmin Role = "admin"
)

type Stage string

const (
	StageDev   Stage = "dev"
	StageStage Stage = "stage"
	StageProd  Stage = "prod"
)

type Action string

const (
	ActionReadPlain      Action = "read_plain"
	ActionEditFragment   Action = "edit_fragment"
	ActionDirectApply    Action = "direct_apply"
	ActionApproveRequest Action = "approve_request"
	ActionRequestSecret  Action = "request_view_secret"
	ActionDirectSecret   Action = "direct_view_secret"
	ActionRotateSecret   Action = "rotate_secret"
	ActionRestore        Action = "restore"
	ActionManageUsers    Action = "manage_users"
)

type RequestType string

const (
	RequestTypeChangeConfig RequestType = "change_config"
	RequestTypeViewSecret   RequestType = "view_secret"
	RequestTypeRotateSecret RequestType = "rotate_secret"
	RequestTypeRestore      RequestType = "restore"
)

type Decision string

const (
	DecisionAllowed         Decision = "allowed"
	DecisionRequestRequired Decision = "request_required"
	DecisionApproveOnly     Decision = "approve_only"
	DecisionDenied          Decision = "denied"
)

type PermissionSummary struct {
	CanManageUsers        bool
	CanDirectApply        bool
	CanViewSecretDirectly bool
	CanApproveRequests    bool
	CanSubmitChanges      bool
	CanRestore            bool
}
