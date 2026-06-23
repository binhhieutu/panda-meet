package call

import (
	"context"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	"github.com/binhhieutu/panda-meet/apps/api/ent/callparticipant"
	"github.com/binhhieutu/panda-meet/apps/api/ent/callsession"
	"github.com/google/uuid"
)

// EntRepository persists call data through Ent.
type EntRepository struct {
	client *ent.Client
}

// NewEntRepository creates an Ent-backed call repository.
func NewEntRepository(client *ent.Client) *EntRepository {
	return &EntRepository{client: client}
}

// CreateCall creates an active call and records the starter as joined.
func (r *EntRepository) CreateCall(ctx context.Context, input CreateCallInput) (CallSession, error) {
	callType, err := entCallType(input.Type)
	if err != nil {
		return CallSession{}, err
	}
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return CallSession{}, err
	}
	committed := false
	defer rollbackEntTx(tx, &committed)

	callID := uuid.New()
	session, err := tx.Client().CallSession.Create().
		SetID(callID).
		SetLivekitRoomName(liveKitRoomName(input.WorkspaceID, callID)).
		SetType(callType).
		SetStatus(callsession.StatusActive).
		SetWorkspaceID(input.WorkspaceID).
		SetRoomID(input.RoomID).
		SetStartedBy(input.StartedBy).
		Save(ctx)
	if err != nil {
		return CallSession{}, err
	}
	if err := createJoinedParticipant(ctx, tx.Client(), mapEntCallSession(session), input.StartedBy, ""); err != nil {
		return CallSession{}, err
	}
	if err := tx.Commit(); err != nil {
		return CallSession{}, err
	}
	committed = true
	return mapEntCallSession(session), nil
}

// GetActiveCallForMember loads an active workspace call visible to a room member.
func (r *EntRepository) GetActiveCallForMember(ctx context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, error) {
	session, err := loadActiveCallForMember(ctx, r.client, workspaceID, callID, userID)
	if err != nil {
		return CallSession{}, err
	}
	return mapEntCallSession(session), nil
}

// GetCallForMember loads a workspace call visible to a room member, including ended calls.
func (r *EntRepository) GetCallForMember(ctx context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, error) {
	session, err := loadAccessibleCallForMember(ctx, r.client, workspaceID, callID, userID)
	if err != nil {
		return CallSession{}, err
	}
	return mapEntCallSession(session), nil
}

// JoinCall marks the caller participant row as joined for an accessible call.
func (r *EntRepository) JoinCall(ctx context.Context, input JoinCallInput) (CallSession, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return CallSession{}, err
	}
	committed := false
	defer rollbackEntTx(tx, &committed)

	session, err := claimActiveCallForMember(ctx, tx.Client(), input.WorkspaceID, input.CallID, input.UserID)
	if err != nil {
		return CallSession{}, err
	}
	domainSession := mapEntCallSession(session)
	if err := upsertJoinedParticipant(ctx, tx.Client(), domainSession, input.UserID, input.LiveKitIdentity); err != nil {
		return CallSession{}, err
	}
	if err := tx.Commit(); err != nil {
		return CallSession{}, err
	}
	committed = true
	return domainSession, nil
}

// EndCall marks an accessible active call ended and records the caller leaving.
func (r *EntRepository) EndCall(ctx context.Context, input EndCallInput) (CallSession, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return CallSession{}, err
	}
	committed := false
	defer rollbackEntTx(tx, &committed)

	affected, err := tx.Client().CallSession.Update().
		Where(activeAccessibleCallPredicates(input.WorkspaceID, input.CallID, input.UserID)...).
		SetStatus(callsession.StatusEnded).
		SetEndedAt(input.EndedAt).
		Save(ctx)
	if err != nil {
		return CallSession{}, err
	}
	if affected == 0 {
		return CallSession{}, activeCallUnavailableError(ctx, tx.Client(), input.WorkspaceID, input.CallID, input.UserID)
	}
	session, err := loadAccessibleCallForMember(ctx, tx.Client(), input.WorkspaceID, input.CallID, input.UserID)
	if err != nil {
		return CallSession{}, err
	}
	if err := markParticipantLeft(ctx, tx.Client(), mapEntCallSession(session), input.UserID, input.EndedAt); err != nil {
		return CallSession{}, err
	}
	if err := tx.Commit(); err != nil {
		return CallSession{}, err
	}
	committed = true

	out := mapEntCallSession(session)
	out.Status = CallStatusEnded
	out.EndedAt = &input.EndedAt
	return out, nil
}

func createJoinedParticipant(ctx context.Context, client *ent.Client, session CallSession, userID uuid.UUID, identity string) error {
	_, err := client.CallParticipant.Create().
		SetLivekitIdentity(callParticipantIdentity(session.WorkspaceID, userID, identity)).
		SetStatus(callparticipant.StatusJoined).
		SetCallSessionID(session.ID).
		SetUserID(userID).
		Save(ctx)
	return err
}
