package schema

import (
	"time"

	"entgo.io/ent"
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
		field.String("type").NotEmpty(),
		field.String("status").NotEmpty(),
		field.UUID("started_by", uuid.UUID{}),
		field.Time("started_at").Default(time.Now).Immutable(),
		field.Time("ended_at").Optional().Nillable(),
	}
}

func (CallSession) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "room_id", "status"),
	}
}
