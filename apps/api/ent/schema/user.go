package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable(),
		field.UUID("workspace_id", uuid.UUID{}),
		field.String("email").NotEmpty(),
		field.String("password_hash").NotEmpty(),
		field.String("display_name").NotEmpty(),
		field.String("avatar_url").Optional().Nillable(),
		field.String("role").Default("member").NotEmpty(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "email").Unique(),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workspace", Workspace.Type).
			Ref("users").
			Field("workspace_id").
			Unique().
			Required(),
		edge.To("refresh_tokens", RefreshToken.Type),
		edge.To("created_rooms", Room.Type),
		edge.To("sent_messages", Message.Type),
		edge.To("started_call_sessions", CallSession.Type),
		edge.To("call_participants", CallParticipant.Type),
		edge.To("started_recordings", Recording.Type),
		edge.To("room_members", RoomMember.Type),
	}
}
