package schema

import (
	"time"

	"entgo.io/ent"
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
		field.String("status").NotEmpty(),
		field.Time("joined_at").Default(time.Now).Immutable(),
		field.Time("left_at").Optional().Nillable(),
	}
}
