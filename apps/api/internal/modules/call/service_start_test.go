package call

import (
	"context"
	"errors"
	"testing"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
)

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
	assertEnsureDirectRoomInput(t, env, testWorkspaceID, testCallerID, testPeerID)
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
			assertGetRoomForMemberInput(t, env, testWorkspaceID, testGroupRoomID, testCallerID)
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
	assertGetRoomForMemberInput(t, env, testWorkspaceID, testGroupRoomID, testCallerID)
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
	assertGetRoomForMemberInput(t, env, testWorkspaceID, env.rooms.getRoom.ID, testCallerID)
	if env.calls.createCalls != 0 || env.tokens.issueCalls != 0 {
		t.Fatalf("calls = create:%d token:%d, want no call side effects", env.calls.createCalls, env.tokens.issueCalls)
	}
}
