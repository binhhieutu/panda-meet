package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type Recording struct {
	ent.Schema
}

func (Recording) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("workspace_id", uuid.UUID{}),
		field.UUID("call_session_id", uuid.UUID{}),
		field.String("egress_id").Optional().Nillable().Unique(),
		field.String("status").NotEmpty(),
		field.String("object_key").Optional().Nillable(),
		field.UUID("started_by", uuid.UUID{}),
		field.Time("started_at").Default(time.Now).Immutable(),
		field.Time("ended_at").Optional().Nillable(),
		field.Int("duration_seconds").Optional().Nillable(),
	}
}

func (Recording) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workspace", Workspace.Type).
			Ref("recordings").
			Field("workspace_id").
			Unique().
			Required(),
		edge.From("call_session", CallSession.Type).
			Ref("recordings").
			Field("call_session_id").
			Unique().
			Required(),
		edge.From("starter", User.Type).
			Ref("started_recordings").
			Field("started_by").
			Unique().
			Required(),
	}
}
