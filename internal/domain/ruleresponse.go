package domain

type RuleResponse struct {
	ID          int64   `json:"id"`
	Description string  `json:"description"`
	DelayMS     float32 `json:"delay_ms"`
	Header      string  `json:"header"`
	Body        string  `json:"body"`
	StatusCode  int     `json:"status_code"`
	Weight      uint8   `json:"weight"`
}
