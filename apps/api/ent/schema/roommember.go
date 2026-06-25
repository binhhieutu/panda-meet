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

type RoomMember struct {
	ent.Schema
}

func (RoomMember) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("room_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.Enum("role").Values("owner", "admin", "member").Default("member"),
		field.Time("joined_at").Default(time.Now).Immutable(),
	}
}

func (RoomMember) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"room_members_role_check": "role IN ('owner', 'admin', 'member')",
		}),
	}
}

func (RoomMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("room_id", "user_id").Unique(),
		index.Fields("user_id", "room_id").
			StorageKey("room_members_user_id_room_id"),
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
