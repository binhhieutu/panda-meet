package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type CallParticipant struct {
	ent.Schema
}

func (CallParticipant) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("call_session_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.String("livekit_identity").NotEmpty(),
		field.Enum("status").Values("joined", "left"),
		field.Time("joined_at").Default(time.Now).Immutable(),
		field.Time("left_at").Optional().Nillable(),
	}
}

func (CallParticipant) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"call_participants_status_check": "status IN ('joined', 'left')",
		}),
	}
}

func (CallParticipant) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("call_session", CallSession.Type).
			Ref("participants").
			Field("call_session_id").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("call_participants").
			Field("user_id").
			Unique().
			Required(),
	}
}
