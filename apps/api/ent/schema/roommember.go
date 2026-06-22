package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type RoomMember struct {
	ent.Schema
}

func (RoomMember) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("room_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.String("role").Default("member").NotEmpty(),
		field.Time("joined_at").Default(time.Now).Immutable(),
	}
}

func (RoomMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("room_id", "user_id").Unique(),
	}
}

func (RoomMember) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("room", Room.Type).
			Ref("room_members").
			Field("room_id").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("room_members").
			Field("user_id").
			Unique().
			Required(),
	}
}
