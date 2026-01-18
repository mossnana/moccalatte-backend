package domain

import "time"

type History struct {
	ID              int64               `json:"id"`
	CreatedAt       time.Time           `json:"created_at"`
	Method          string              `json:"method"`
	URL             string              `json:"url"`
	RequestHeaders  map[string][]string `json:"request_headers"`
	RequestBody     string              `json:"request_body"`
	StatusCode      int                 `json:"status_code"`
	ResponseHeaders map[string][]string `json:"response_headers"`
	ResponseBody    string              `json:"response_body"`
	LatencyMS       int                 `json:"latency_ms"`
	ClientIP        string              `json:"client_ip"`
}
