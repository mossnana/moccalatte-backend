package domain

type RuleRequest struct {
	ID       int64            `json:"id"`
	Method   RuleMethod       `json:"method"`
	Operator RuleOperatorEnum `json:"operator"`
	Rule     Rule             `json:"rule"`
}
