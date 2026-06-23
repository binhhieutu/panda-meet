package call

import (
	"context"
	"errors"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
	"github.com/google/uuid"
)

// ServiceConfig contains dependencies for Service.
type ServiceConfig struct {
	Rooms  RoomRepository
	Calls  CallRepository
	Tokens TokenIssuer
	Now    func() time.Time
}

// Service coordinates call session use cases.
type Service struct {
	rooms  RoomRepository
	calls  CallRepository
	tokens TokenIssuer
	now    func() time.Time
}

// NewService validates dependencies and creates a call service.
func NewService(config ServiceConfig) (*Service, error) {
	if isNilDependency(config.Rooms) {
		return nil, errors.New("call room repository is required")
	}
	if isNilDependency(config.Calls) {
		return nil, errors.New("call repository is required")
	}
	if isNilDependency(config.Tokens) {
		return nil, errors.New("call token issuer is required")
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		rooms:  config.Rooms,
		calls:  config.Calls,
		tokens: config.Tokens,
		now:    now,
	}, nil
}

// StartDirectCall creates a direct call with peer and joins the starter.
func (s *Service) StartDirectCall(ctx context.Context, workspaceID, userID, peerID uuid.UUID) (CallSession, LiveKitJoin, error) {
	if userID == peerID {
		return CallSession{}, LiveKitJoin{}, ErrInvalidArgument
	}
	room, err := s.rooms.EnsureDirectRoom(ctx, workspaceID, userID, peerID)
	if err != nil {
		return CallSession{}, LiveKitJoin{}, mapRoomError(err)
	}
	session, err := s.createAndJoin(ctx, CreateCallInput{
		WorkspaceID: workspaceID,
		RoomID:      room.ID,
		Type:        CallTypeDirect,
		StartedBy:   userID,
	}, userID)
	if err != nil {
		return CallSession{}, LiveKitJoin{}, err
	}
	join, err := s.issueJoin(session, userID)
	if err != nil {
		return CallSession{}, LiveKitJoin{}, err
	}
	return session, join, nil
}

// StartGroupCall creates a call for a group room and joins the starter.
func (s *Service) StartGroupCall(ctx context.Context, workspaceID, roomID, userID uuid.UUID) (CallSession, LiveKitJoin, error) {
	room, err := s.rooms.GetRoomForMember(ctx, workspaceID, roomID, userID)
	if err != nil {
		return CallSession{}, LiveKitJoin{}, mapRoomError(err)
	}
	if room.Type != roompkg.RoomTypeGroup {
		return CallSession{}, LiveKitJoin{}, ErrInvalidArgument
	}
	session, err := s.createAndJoin(ctx, CreateCallInput{
		WorkspaceID: workspaceID,
		RoomID:      room.ID,
		Type:        CallTypeGroup,
		StartedBy:   userID,
	}, userID)
	if err != nil {
		return CallSession{}, LiveKitJoin{}, err
	}
	join, err := s.issueJoin(session, userID)
	if err != nil {
		return CallSession{}, LiveKitJoin{}, err
	}
	return session, join, nil
}

// JoinCall joins an active call and returns a LiveKit join token.
func (s *Service) JoinCall(ctx context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, LiveKitJoin, error) {
	session, err := s.calls.GetActiveCallForMember(ctx, workspaceID, callID, userID)
	if err != nil {
		return CallSession{}, LiveKitJoin{}, mapJoinLookupError(err)
	}
	session = normalizeLiveKitRoomName(session)
	if session.Status == CallStatusEnded {
		return CallSession{}, LiveKitJoin{}, ErrCallEnded
	}
	session, err = s.calls.JoinCall(ctx, JoinCallInput{
		WorkspaceID:     workspaceID,
		CallID:          callID,
		UserID:          userID,
		LiveKitIdentity: participantIdentity(workspaceID, userID),
	})
	if err != nil {
		return CallSession{}, LiveKitJoin{}, mapJoinLookupError(err)
	}
	session = normalizeLiveKitRoomName(session)
	if session.Status == CallStatusEnded {
		return CallSession{}, LiveKitJoin{}, ErrCallEnded
	}
	join, err := s.issueJoin(session, userID)
	if err != nil {
		return CallSession{}, LiveKitJoin{}, err
	}
	return session, join, nil
}

// EndCall ends a call and marks the caller as left.
func (s *Service) EndCall(ctx context.Context, workspaceID, callID, userID uuid.UUID) (CallSession, error) {
	session, err := s.calls.EndCall(ctx, EndCallInput{
		WorkspaceID: workspaceID,
		CallID:      callID,
		UserID:      userID,
		EndedAt:     s.now().UTC(),
	})
	if err != nil {
		return CallSession{}, mapCallError(err)
	}
	return normalizeLiveKitRoomName(session), nil
}

func (s *Service) createAndJoin(ctx context.Context, input CreateCallInput, userID uuid.UUID) (CallSession, error) {
	session, err := s.calls.CreateCall(ctx, input)
	if err != nil {
		return CallSession{}, mapCallError(err)
	}
	session = normalizeLiveKitRoomName(session)
	session, err = s.calls.JoinCall(ctx, JoinCallInput{
		WorkspaceID:     session.WorkspaceID,
		CallID:          session.ID,
		UserID:          userID,
		LiveKitIdentity: participantIdentity(session.WorkspaceID, userID),
	})
	if err != nil {
		return CallSession{}, mapCallError(err)
	}
	return normalizeLiveKitRoomName(session), nil
}

func (s *Service) issueJoin(session CallSession, userID uuid.UUID) (LiveKitJoin, error) {
	token, err := s.tokens.IssueJoinToken(livekit.JoinTokenInput{
		RoomName:            session.LiveKitRoomName,
		ParticipantIdentity: participantIdentity(session.WorkspaceID, userID),
	})
	if err != nil {
		return LiveKitJoin{}, err
	}
	return LiveKitJoin{
		RoomName:            token.RoomName,
		ParticipantIdentity: token.ParticipantIdentity,
		Token:               token.Token,
		URL:                 token.URL,
	}, nil
}

func normalizeLiveKitRoomName(session CallSession) CallSession {
	session.LiveKitRoomName = liveKitRoomName(session.WorkspaceID, session.ID)
	return session
}
