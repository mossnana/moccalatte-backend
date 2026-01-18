package entschema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// RuleResponse holds the schema definition for the RuleResponse entity.
type RuleResponse struct {
	ent.Schema
}

// Fields of the RuleResponse.
func (RuleResponse) Fields() []ent.Field {
	return []ent.Field{
		field.String("description"),
		field.Float32("delay_ms"),
		field.String("header"),
		field.String("body"),
		field.Int("status_code"),
		field.Uint8("weight"),
	}
}

// Edges of the RuleResponse.
func (RuleResponse) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("rule", Rule{}).
			Ref("responses").
			Unique().
			Required(),
	}
}
