package domain

type RuleOperatorEnum = int

const (
	RuleOperatorPathEq RuleOperatorEnum = iota
	RuleOperatorPathStartWith
	RuleOperatorPathContains
	RuleOperatorRequestBodyContains
	RuleOperatorRequestBodyParameterMatches
)

var (
	RuleOperatorDescription = []string{
		"Request path exactly matches",
		"Request path starts with",
		"Request path contains",
		"Request body contains",
		"Request body parameter matches",
	}
)
