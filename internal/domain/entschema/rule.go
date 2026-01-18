package entschema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Rule struct {
	ent.Schema
}

func (Rule) Fields() []ent.Field {
	return []ent.Field{
		field.String("path"),
		field.String("description"),
		field.Bool("enable"),
		field.Int64("workspace_id").Optional(),
	}
}

func (Rule) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workspace", Workspace{}).
			Ref("rules").
			Unique().
			Field("workspace_id"),
		edge.To("requests", RuleRequest{}),
		edge.To("responses", RuleResponse{}),
	}
}
