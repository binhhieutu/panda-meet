package call

import (
	"context"
	"errors"
	"testing"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
)

func TestNewServiceRejectsMissingDependencies(t *testing.T) {
	env := newCallTestEnv()
	var nilRooms *fakeRoomRepository
	var nilCalls *fakeCallRepository
	var nilTokens *fakeTokenIssuer
	tests := []struct {
		name   string
		config ServiceConfig
	}{
		{name: "room repository", config: ServiceConfig{Calls: env.calls, Tokens: env.tokens}},
		{name: "typed nil room repository", config: ServiceConfig{Rooms: nilRooms, Calls: env.calls, Tokens: env.tokens}},
		{name: "call repository", config: ServiceConfig{Rooms: env.rooms, Tokens: env.tokens}},
		{name: "typed nil call repository", config: ServiceConfig{Rooms: env.rooms, Calls: nilCalls, Tokens: env.tokens}},
		{name: "token issuer", config: ServiceConfig{Rooms: env.rooms, Calls: env.calls}},
		{name: "typed nil token issuer", config: ServiceConfig{Rooms: env.rooms, Calls: env.calls, Tokens: nilTokens}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewService(tt.config); err == nil {
				t.Fatalf("NewService() error = nil, want dependency error")
			}
		})
	}
}

func TestNewServiceDefaultsNilClockToCurrentUTCTime(t *testing.T) {
	env := newCallTestEnv()
	active := env.calls.addCall(CallSession{ID: testCallID, WorkspaceID: testWorkspaceID, Status: CallStatusActive}, testCallerID)
	service, err := NewService(ServiceConfig{
		Rooms:  env.rooms,
		Calls:  env.calls,
		Tokens: env.tokens,
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	before := time.Now().UTC()
	got, err := service.EndCall(context.Background(), active.WorkspaceID, active.ID, testCallerID)
	after := time.Now().UTC()
	if err != nil {
		t.Fatalf("EndCall() error = %v", err)
	}

	endedAt := env.calls.lastEnd.EndedAt
	if endedAt.IsZero() {
		t.Fatal("EndCall() EndedAt is zero, want default clock time")
	}
	if endedAt.Location() != time.UTC {
		t.Fatalf("EndCall() EndedAt location = %v, want UTC", endedAt.Location())
	}
	if endedAt.Before(before) || endedAt.After(after) {
		t.Fatalf("EndCall() EndedAt = %v, want between %v and %v", endedAt, before, after)
	}
	if got.EndedAt == nil || !got.EndedAt.Equal(endedAt) {
		t.Fatalf("EndCall() returned EndedAt = %v, want repository EndedAt %v", got.EndedAt, endedAt)
	}
}

func TestStartDirectCallRejectsSelfPeerWithoutSideEffects(t *testing.T) {
	env := newCallTestEnv()
	service := env.service(t)

	_, _, err := service.StartDirectCall(context.Background(), testWorkspaceID, testCallerID, testCallerID)
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("StartDirectCall() error = %v, want %v", err, ErrInvalidArgument)
	}
	assertNoSideEffects(t, env)
}

func TestStartDirectCallCreatesDirectCallJoinsStarterAndIssuesToken(t *testing.T) {
	env := newCallTestEnv()
	service := env.service(t)

	got, join, err := service.StartDirectCall(context.Background(), testWorkspaceID, testCallerID, testPeerID)
	if err != nil {
		t.Fatalf("StartDirectCall() error = %v", err)
	}
	assertStartedCall(t, got, CallTypeDirect, env.rooms.directRoom.ID)
	assertJoin(t, join, got)
	if env.rooms.ensureDirectCalls != 1 || env.calls.createCalls != 1 || env.calls.joinCalls != 1 || env.tokens.issueCalls != 1 {
		t.Fatalf("calls = room:%d create:%d join:%d token:%d, want all 1",
			env.rooms.ensureDirectCalls, env.calls.createCalls, env.calls.joinCalls, env.tokens.issueCalls)
	}
	if env.calls.lastCreate.Type != CallTypeDirect || env.calls.lastCreate.StartedBy != testCallerID {
		t.Fatalf("CreateCall() input = %#v, want direct started by caller", env.calls.lastCreate)
	}
	if env.calls.lastJoin.LiveKitIdentity != wantParticipantIdentity(testWorkspaceID, testCallerID) {
		t.Fatalf("JoinCall() identity = %q, want caller workspace identity", env.calls.lastJoin.LiveKitIdentity)
	}
}

func TestStartGroupCallRejectsInaccessibleRoomAsForbidden(t *testing.T) {
	tests := map[string]error{
		"room not found": roompkg.ErrRoomNotFound,
		"forbidden":      roompkg.ErrForbidden,
	}

	for name, roomErr := range tests {
		t.Run(name, func(t *testing.T) {
			env := newCallTestEnv()
			env.rooms.getRoomErr = roomErr
			service := env.service(t)

			_, _, err := service.StartGroupCall(context.Background(), testWorkspaceID, testGroupRoomID, testCallerID)
			if !errors.Is(err, ErrForbidden) {
				t.Fatalf("StartGroupCall() error = %v, want %v", err, ErrForbidden)
			}
			if env.rooms.getRoomCalls != 1 || env.calls.createCalls != 0 || env.tokens.issueCalls != 0 {
				t.Fatalf("calls = get:%d create:%d token:%d, want only room lookup",
					env.rooms.getRoomCalls, env.calls.createCalls, env.tokens.issueCalls)
			}
		})
	}
}

func TestStartGroupCallCreatesGroupCallJoinsStarterAndIssuesToken(t *testing.T) {
	env := newCallTestEnv()
	service := env.service(t)

	got, join, err := service.StartGroupCall(context.Background(), testWorkspaceID, testGroupRoomID, testCallerID)
	if err != nil {
		t.Fatalf("StartGroupCall() error = %v", err)
	}
	assertStartedCall(t, got, CallTypeGroup, testGroupRoomID)
	assertJoin(t, join, got)
	if env.rooms.getRoomCalls != 1 || env.calls.createCalls != 1 || env.calls.joinCalls != 1 || env.tokens.issueCalls != 1 {
		t.Fatalf("calls = get:%d create:%d join:%d token:%d, want all 1",
			env.rooms.getRoomCalls, env.calls.createCalls, env.calls.joinCalls, env.tokens.issueCalls)
	}
	if env.calls.lastCreate.Type != CallTypeGroup || env.calls.lastCreate.RoomID != testGroupRoomID {
		t.Fatalf("CreateCall() input = %#v, want group room call", env.calls.lastCreate)
	}
}

func TestStartGroupCallRejectsDirectRoom(t *testing.T) {
	env := newCallTestEnv()
	env.rooms.getRoom.Type = roompkg.RoomTypeDirect
	service := env.service(t)

	_, _, err := service.StartGroupCall(context.Background(), testWorkspaceID, env.rooms.getRoom.ID, testCallerID)
	if !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("StartGroupCall() error = %v, want %v", err, ErrInvalidArgument)
	}
	if env.calls.createCalls != 0 || env.tokens.issueCalls != 0 {
		t.Fatalf("calls = create:%d token:%d, want no call side effects", env.calls.createCalls, env.tokens.issueCalls)
	}
}

func TestJoinCallRejectsEndedCall(t *testing.T) {
	env := newCallTestEnv()
	ended := env.calls.addCall(CallSession{ID: testCallID, WorkspaceID: testWorkspaceID, Status: CallStatusEnded}, testCallerID)
	service := env.service(t)

	_, _, err := service.JoinCall(context.Background(), ended.WorkspaceID, ended.ID, testCallerID)
	if !errors.Is(err, ErrCallEnded) {
		t.Fatalf("JoinCall() error = %v, want %v", err, ErrCallEnded)
	}
	if env.calls.joinCalls != 0 || env.tokens.issueCalls != 0 {
		t.Fatalf("calls = join:%d token:%d, want no join side effects", env.calls.joinCalls, env.tokens.issueCalls)
	}
}

func TestJoinCallRejectsInaccessibleCallAsNotFound(t *testing.T) {
	env := newCallTestEnv()
	env.calls.getActiveErr = ErrForbidden
	service := env.service(t)

	_, _, err := service.JoinCall(context.Background(), testWorkspaceID, testCallID, testCallerID)
	if !errors.Is(err, ErrCallNotFound) {
		t.Fatalf("JoinCall() error = %v, want %v", err, ErrCallNotFound)
	}
	if env.calls.joinCalls != 0 || env.tokens.issueCalls != 0 {
		t.Fatalf("calls = join:%d token:%d, want no join side effects", env.calls.joinCalls, env.tokens.issueCalls)
	}
}

func TestJoinCallRejectsMissingActiveCallAsNotFound(t *testing.T) {
	env := newCallTestEnv()
	service := env.service(t)

	_, _, err := service.JoinCall(context.Background(), testWorkspaceID, testCallID, testCallerID)
	if !errors.Is(err, ErrCallNotFound) {
		t.Fatalf("JoinCall() error = %v, want %v", err, ErrCallNotFound)
	}
	if env.calls.joinCalls != 0 || env.tokens.issueCalls != 0 {
		t.Fatalf("calls = join:%d token:%d, want no join side effects", env.calls.joinCalls, env.tokens.issueCalls)
	}
}

func TestJoinCallJoinsActiveCallAndIssuesToken(t *testing.T) {
	env := newCallTestEnv()
	active := env.calls.addCall(CallSession{ID: testCallID, WorkspaceID: testWorkspaceID, Status: CallStatusActive}, testCallerID)
	service := env.service(t)

	got, join, err := service.JoinCall(context.Background(), active.WorkspaceID, active.ID, testCallerID)
	if err != nil {
		t.Fatalf("JoinCall() error = %v", err)
	}
	assertJoin(t, join, got)
	if env.calls.joinCalls != 1 || env.tokens.issueCalls != 1 {
		t.Fatalf("calls = join:%d token:%d, want 1 each", env.calls.joinCalls, env.tokens.issueCalls)
	}
}

func TestEndCallMarksCallEndedAndCallerLeft(t *testing.T) {
	env := newCallTestEnv()
	active := env.calls.addCall(CallSession{ID: testCallID, WorkspaceID: testWorkspaceID, Status: CallStatusActive}, testCallerID)
	env.calls.addJoinedParticipant(active.ID, testCallerID, wantParticipantIdentity(testWorkspaceID, testCallerID))
	service := env.service(t)

	got, err := service.EndCall(context.Background(), active.WorkspaceID, active.ID, testCallerID)
	if err != nil {
		t.Fatalf("EndCall() error = %v", err)
	}
	if got.Status != CallStatusEnded || got.EndedAt == nil || !got.EndedAt.Equal(testEndedAt) {
		t.Fatalf("EndCall() = %#v, want ended at fixed time", got)
	}
	leftAt := env.calls.participants[active.ID][testCallerID].leftAt
	if leftAt == nil || !leftAt.Equal(testEndedAt) {
		t.Fatalf("participant leftAt = %v, want %v", leftAt, testEndedAt)
	}
	if env.calls.lastEnd.EndedAt != testEndedAt {
		t.Fatalf("EndCall() input endedAt = %v, want %v", env.calls.lastEnd.EndedAt, testEndedAt)
	}
}
