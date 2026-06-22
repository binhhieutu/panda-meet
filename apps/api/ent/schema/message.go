package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type Message struct {
	ent.Schema
}

func (Message) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("workspace_id", uuid.UUID{}),
		field.UUID("room_id", uuid.UUID{}),
		field.UUID("sender_id", uuid.UUID{}),
		field.String("body").NotEmpty(),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("edited_at").Optional().Nillable(),
		field.Time("deleted_at").Optional().Nillable(),
	}
}

func (Message) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "room_id", "created_at"),
	}
}

func (Message) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workspace", Workspace.Type).
			Ref("messages").
			Field("workspace_id").
			Unique().
			Required(),
		edge.From("room", Room.Type).
			Ref("messages").
			Field("room_id").
			Unique().
			Required(),
		edge.From("sender", User.Type).
			Ref("sent_messages").
			Field("sender_id").
			Unique().
			Required(),
	}
}
