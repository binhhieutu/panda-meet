package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type CallSession struct {
	ent.Schema
}

func (CallSession) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("workspace_id", uuid.UUID{}),
		field.UUID("room_id", uuid.UUID{}),
		field.String("livekit_room_name").NotEmpty(),
		field.Enum("type").Values("direct", "group"),
		field.Enum("status").Values("active", "ended"),
		field.UUID("started_by", uuid.UUID{}),
		field.Time("started_at").Default(time.Now).Immutable(),
		field.Time("ended_at").Optional().Nillable(),
	}
}

func (CallSession) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"call_sessions_type_check":   "type IN ('direct', 'group')",
			"call_sessions_status_check": "status IN ('active', 'ended')",
		}),
	}
}

func (CallSession) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "room_id", "status"),
	}
}

func (CallSession) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workspace", Workspace.Type).
			Ref("call_sessions").
			Field("workspace_id").
			Unique().
			Required(),
		edge.From("room", Room.Type).
			Ref("call_sessions").
			Field("room_id").
			Unique().
			Required(),
		edge.From("starter", User.Type).
			Ref("started_call_sessions").
			Field("started_by").
			Unique().
			Required(),
		edge.To("participants", CallParticipant.Type),
		edge.To("recordings", Recording.Type),
	}
}
