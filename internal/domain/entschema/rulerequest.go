package entschema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// RuleRequest holds the schema definition for the RuleRequest entity.
type RuleRequest struct {
	ent.Schema
}

// Fields of the RuleRequest.
func (RuleRequest) Fields() []ent.Field {
	return []ent.Field{
		field.Int("method"),
		field.Int("operator"),
	}
}

// Edges of the RuleRequest.
func (RuleRequest) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("rule", Rule{}).
			Ref("requests").
			Unique().
			Required(),
	}
}
