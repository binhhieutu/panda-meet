package call

import (
	"context"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	"github.com/binhhieutu/panda-meet/apps/api/ent/callparticipant"
	"github.com/binhhieutu/panda-meet/apps/api/ent/callsession"
	entroom "github.com/binhhieutu/panda-meet/apps/api/ent/room"
	entroommember "github.com/binhhieutu/panda-meet/apps/api/ent/roommember"
	"github.com/google/uuid"
)

func scopedActiveCallQuery(client *ent.Client, workspaceID, callID, userID uuid.UUID) *ent.CallSessionQuery {
	return client.CallSession.Query().
		Select(
			callsession.FieldID,
			callsession.FieldWorkspaceID,
			callsession.FieldRoomID,
			callsession.FieldLivekitRoomName,
			callsession.FieldType,
			callsession.FieldStatus,
			callsession.FieldStartedBy,
			callsession.FieldStartedAt,
			callsession.FieldEndedAt,
		).
		Where(
			callsession.WorkspaceID(workspaceID),
			callsession.StatusEQ(callsession.StatusActive),
			callsession.ID(callID),
			callsession.HasRoomWith(entroom.HasRoomMembersWith(entroommember.UserID(userID))),
		)
}

func loadActiveCallForMember(ctx context.Context, client *ent.Client, workspaceID, callID, userID uuid.UUID) (*ent.CallSession, error) {
	session, err := scopedActiveCallQuery(client, workspaceID, callID, userID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrCallNotFound
	}
	return session, err
}

func entCallType(value string) (callsession.Type, error) {
	switch value {
	case CallTypeDirect:
		return callsession.TypeDirect, nil
	case CallTypeGroup:
		return callsession.TypeGroup, nil
	default:
		return "", ErrInvalidArgument
	}
}

func mapEntCallSession(session *ent.CallSession) CallSession {
	return CallSession{
		ID:              session.ID,
		WorkspaceID:     session.WorkspaceID,
		RoomID:          session.RoomID,
		LiveKitRoomName: session.LivekitRoomName,
		Type:            string(session.Type),
		Status:          string(session.Status),
		StartedBy:       session.StartedBy,
		StartedAt:       session.StartedAt,
		EndedAt:         session.EndedAt,
	}
}

func upsertJoinedParticipant(ctx context.Context, client *ent.Client, session CallSession, userID uuid.UUID, identity string) error {
	participant, err := client.CallParticipant.Query().
		Where(callparticipant.CallSessionID(session.ID), callparticipant.UserID(userID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return createJoinedParticipant(ctx, client, session, userID, identity)
	}
	if err != nil {
		return err
	}
	_, err = client.CallParticipant.Update().
		Where(callparticipant.ID(participant.ID)).
		SetLivekitIdentity(callParticipantIdentity(session.WorkspaceID, userID, identity)).
		SetStatus(callparticipant.StatusJoined).
		ClearLeftAt().
		Save(ctx)
	return err
}

func markParticipantLeft(ctx context.Context, client *ent.Client, session CallSession, userID uuid.UUID, leftAt time.Time) error {
	affected, err := client.CallParticipant.Update().
		Where(callparticipant.CallSessionID(session.ID), callparticipant.UserID(userID)).
		SetStatus(callparticipant.StatusLeft).
		SetLeftAt(leftAt).
		Save(ctx)
	if err != nil || affected > 0 {
		return err
	}
	_, err = client.CallParticipant.Create().
		SetLivekitIdentity(participantIdentity(session.WorkspaceID, userID)).
		SetStatus(callparticipant.StatusLeft).
		SetLeftAt(leftAt).
		SetCallSessionID(session.ID).
		SetUserID(userID).
		Save(ctx)
	return err
}

func callParticipantIdentity(workspaceID, userID uuid.UUID, identity string) string {
	if identity != "" {
		return identity
	}
	return participantIdentity(workspaceID, userID)
}

func rollbackEntTx(tx *ent.Tx, committed *bool) {
	if !*committed {
		_ = tx.Rollback()
	}
}
