package domain

type Workspace struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enable"`
	Rule        []Rule `json:"rules"`
}
