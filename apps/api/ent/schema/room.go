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

type Room struct {
	ent.Schema
}

func (Room) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("workspace_id", uuid.UUID{}),
		field.String("name").NotEmpty(),
		field.Enum("type").Values("direct", "group"),
		field.UUID("created_by", uuid.UUID{}),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (Room) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"rooms_type_check": "type IN ('direct', 'group')",
		}),
	}
}

func (Room) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "created_at", "id").
			StorageKey("rooms_workspace_id_created_at_id"),
	}
}

func (Room) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workspace", Workspace.Type).
			Ref("rooms").
			Field("workspace_id").
			Unique().
			Required(),
		edge.From("creator", User.Type).
			Ref("created_rooms").
			Field("created_by").
			Unique().
			Required(),
		edge.To("room_members", RoomMember.Type),
		edge.To("messages", Message.Type),
		edge.To("call_sessions", CallSession.Type),
	}
}
