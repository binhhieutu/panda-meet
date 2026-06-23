package call

import (
	"context"
	"fmt"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
	"github.com/google/uuid"
)

type fakeCallRepository struct {
	nextID       uuid.UUID
	sessions     map[uuid.UUID]CallSession
	members      map[uuid.UUID]map[uuid.UUID]bool
	participants map[uuid.UUID]map[uuid.UUID]fakeParticipant
	createCalls  int
	joinCalls    int
	endCalls     int
	getActiveErr error
	lastCreate   CreateCallInput
	lastJoin     JoinCallInput
	lastEnd      EndCallInput
}

type fakeParticipant struct {
	identity string
	leftAt   *time.Time
}

func newFakeCallRepository(nextID uuid.UUID) *fakeCallRepository {
	return &fakeCallRepository{
		nextID:       nextID,
		sessions:     make(map[uuid.UUID]CallSession),
		members:      make(map[uuid.UUID]map[uuid.UUID]bool),
		participants: make(map[uuid.UUID]map[uuid.UUID]fakeParticipant),
	}
}

func (r *fakeCallRepository) addCall(session CallSession, memberIDs ...uuid.UUID) CallSession {
	r.sessions[session.ID] = session
	if r.members[session.ID] == nil {
		r.members[session.ID] = make(map[uuid.UUID]bool)
	}
	for _, memberID := range memberIDs {
		r.members[session.ID][memberID] = true
	}
	return session
}

func (r *fakeCallRepository) addJoinedParticipant(callID, userID uuid.UUID, identity string) {
	if r.participants[callID] == nil {
		r.participants[callID] = make(map[uuid.UUID]fakeParticipant)
	}
	r.participants[callID][userID] = fakeParticipant{identity: identity}
}

func (r *fakeCallRepository) CreateCall(_ context.Context, input CreateCallInput) (CallSession, error) {
	r.createCalls++
	r.lastCreate = input
	session := CallSession{
		ID:              r.nextID,
		WorkspaceID:     input.WorkspaceID,
		RoomID:          input.RoomID,
		LiveKitRoomName: input.LiveKitRoomName,
		Type:            input.Type,
		Status:          CallStatusActive,
		StartedBy:       input.StartedBy,
		StartedAt:       testStartedAt,
	}
	return r.addCall(session, input.StartedBy), nil
}

func (r *fakeCallRepository) GetActiveCallForMember(_ context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, error) {
	if r.getActiveErr != nil {
		return CallSession{}, r.getActiveErr
	}
	session, ok := r.sessions[callID]
	if !ok || session.WorkspaceID != workspaceID || !r.members[callID][userID] {
		return CallSession{}, ErrCallNotFound
	}
	return session, nil
}

func (r *fakeCallRepository) JoinCall(_ context.Context, input JoinCallInput) (CallSession, error) {
	r.joinCalls++
	r.lastJoin = input
	session, ok := r.sessions[input.CallID]
	if !ok || session.WorkspaceID != input.WorkspaceID {
		return CallSession{}, ErrCallNotFound
	}
	if session.Status == CallStatusEnded {
		return CallSession{}, ErrCallEnded
	}
	r.addJoinedParticipant(input.CallID, input.UserID, input.LiveKitIdentity)
	return session, nil
}

func (r *fakeCallRepository) EndCall(_ context.Context, input EndCallInput) (CallSession, error) {
	r.endCalls++
	r.lastEnd = input
	session, ok := r.sessions[input.CallID]
	if !ok || session.WorkspaceID != input.WorkspaceID {
		return CallSession{}, ErrCallNotFound
	}
	session.Status = CallStatusEnded
	session.EndedAt = &input.EndedAt
	r.sessions[input.CallID] = session
	if participant, ok := r.participants[input.CallID][input.UserID]; ok {
		endedAt := input.EndedAt
		participant.leftAt = &endedAt
		r.participants[input.CallID][input.UserID] = participant
	}
	return session, nil
}

type fakeTokenIssuer struct {
	issueCalls int
	lastInput  livekit.JoinTokenInput
}

func (i *fakeTokenIssuer) IssueJoinToken(input livekit.JoinTokenInput) (livekit.JoinToken, error) {
	i.issueCalls++
	i.lastInput = input
	return livekit.JoinToken{
		RoomName:            input.RoomName,
		ParticipantIdentity: input.ParticipantIdentity,
		Token:               fmt.Sprintf("token:%s:%s", input.RoomName, input.ParticipantIdentity),
		URL:                 "wss://livekit.panda.test",
	}, nil
}
