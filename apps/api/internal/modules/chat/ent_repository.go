package chat

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/binhhieutu/panda-meet/apps/api/ent"
	entmessage "github.com/binhhieutu/panda-meet/apps/api/ent/message"
	"github.com/binhhieutu/panda-meet/apps/api/ent/predicate"
)

// EntRepository persists chat messages through Ent.
type EntRepository struct {
	client *ent.Client
}

// NewEntRepository creates an Ent-backed chat repository.
func NewEntRepository(client *ent.Client) *EntRepository {
	return &EntRepository{client: client}
}

// CreateMessage inserts a workspace-scoped room message.
func (r *EntRepository) CreateMessage(ctx context.Context, input CreateMessageInput) (Message, error) {
	message, err := r.client.Message.Create().
		SetID(input.ID).
		SetWorkspaceID(input.WorkspaceID).
		SetRoomID(input.RoomID).
		SetSenderID(input.SenderID).
		SetBody(input.Body).
		SetCreatedAt(input.CreatedAt).
		Save(ctx)
	if err != nil {
		return Message{}, err
	}
	return mapEntMessage(message), nil
}

// ListMessages lists non-deleted messages scoped by workspace and room.
func (r *EntRepository) ListMessages(ctx context.Context, query ListMessagesQuery) ([]Message, error) {
	entQuery := r.client.Message.Query().
		Select(
			entmessage.FieldID,
			entmessage.FieldWorkspaceID,
			entmessage.FieldRoomID,
			entmessage.FieldSenderID,
			entmessage.FieldBody,
			entmessage.FieldCreatedAt,
		).
		Where(entmessage.WorkspaceID(query.WorkspaceID), entmessage.RoomID(query.RoomID), entmessage.DeletedAtIsNil()).
		Order(entmessage.ByCreatedAt(entsql.OrderAsc()), entmessage.ByID(entsql.OrderAsc()))
	if query.Cursor != nil {
		entQuery.Where(cursorPredicate(query.Cursor))
	}
	if query.Limit > 0 {
		entQuery.Limit(query.Limit)
	}
	rows, err := entQuery.All(ctx)
	if err != nil {
		return nil, err
	}
	messages := make([]Message, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, mapEntMessage(row))
	}
	return messages, nil
}

func cursorPredicate(cursor *MessageCursor) predicate.Message {
	return entmessage.Or(
		entmessage.CreatedAtGT(cursor.CreatedAt),
		entmessage.And(entmessage.CreatedAtEQ(cursor.CreatedAt), entmessage.IDGT(cursor.ID)),
	)
}

func mapEntMessage(message *ent.Message) Message {
	return Message{
		ID:          message.ID,
		WorkspaceID: message.WorkspaceID,
		RoomID:      message.RoomID,
		SenderID:    message.SenderID,
		Body:        message.Body,
		CreatedAt:   message.CreatedAt,
	}
}
