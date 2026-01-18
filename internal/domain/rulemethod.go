package domain

type RuleMethod = int

const (
	RuleMethodGET = iota
	RuleMethodPOST
	RuleMethodPATCH
	RuleMethodPUT
	RuleMethodDELETE
)
