package domain

type Rule struct {
	Path        string         `json:"path"`
	Description string         `json:"description"`
	ID          int64          `json:"id"`
	WorkspaceID int64          `json:"workspace_id"`
	Requests    []RuleRequest  `json:"requests"`
	Responses   []RuleResponse `json:"responses"`
	Enabled     bool           `json:"enable"`
}
