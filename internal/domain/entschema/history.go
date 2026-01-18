package entschema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// History holds the schema definition for the History entity.
type History struct {
	ent.Schema
}

// Fields of the History.
func (History) Fields() []ent.Field {
	return []ent.Field{
		field.Time("created_at").
			Default(time.Now),
		field.String("method"),
		field.String("url"),
		field.JSON("request_headers", map[string][]string{}).
			Optional(),
		field.Text("request_body").
			Optional(),
		field.Int("status_code"),
		field.JSON("response_headers", map[string][]string{}).
			Optional(),
		field.Text("response_body").
			Optional(),
		field.Int("latency_ms"),
		field.String("client_ip").
			Optional(),
	}
}

// Edges of the History.
func (History) Edges() []ent.Edge {
	return nil
}
