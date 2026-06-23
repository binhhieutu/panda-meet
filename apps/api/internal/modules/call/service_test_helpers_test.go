package call

import (
	"context"
	"testing"
	"time"

	roompkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/room"
	"github.com/google/uuid"
)

var (
	testWorkspaceID = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testCallerID    = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	testPeerID      = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	testGroupRoomID = uuid.MustParse("44444444-4444-4444-4444-444444444444")
	testCallID      = uuid.MustParse("55555555-5555-5555-5555-555555555555")
	testStartedAt   = time.Date(2026, 6, 23, 10, 0, 0, 0, time.UTC)
	testEndedAt     = time.Date(2026, 6, 23, 11, 0, 0, 0, time.UTC)
)

type callTestEnv struct {
	rooms  *fakeRoomRepository
	calls  *fakeCallRepository
	tokens *fakeTokenIssuer
}

func newCallTestEnv() *callTestEnv {
	return &callTestEnv{
		rooms:  newFakeRoomRepository(),
		calls:  newFakeCallRepository(testCallID),
		tokens: &fakeTokenIssuer{},
	}
}

func (e *callTestEnv) service(t *testing.T) *Service {
	t.Helper()
	service, err := NewService(ServiceConfig{
		Rooms:  e.rooms,
		Calls:  e.calls,
		Tokens: e.tokens,
		Now:    func() time.Time { return testEndedAt },
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	return service
}

func assertNoSideEffects(t *testing.T, env *callTestEnv) {
	t.Helper()
	if env.rooms.ensureDirectCalls != 0 || env.rooms.getRoomCalls != 0 ||
		env.calls.createCalls != 0 || env.calls.joinCalls != 0 || env.calls.endCalls != 0 || env.tokens.issueCalls != 0 {
		t.Fatalf("side effects = room direct:%d get:%d create:%d join:%d end:%d token:%d, want 0",
			env.rooms.ensureDirectCalls, env.rooms.getRoomCalls,
			env.calls.createCalls, env.calls.joinCalls, env.calls.endCalls, env.tokens.issueCalls)
	}
}

func assertStartedCall(t *testing.T, got CallSession, wantType string, wantRoomID uuid.UUID) {
	t.Helper()
	if got.ID != testCallID || got.WorkspaceID != testWorkspaceID || got.RoomID != wantRoomID {
		t.Fatalf("call identity = %#v, want call/workspace/room ids", got)
	}
	if got.Type != wantType || got.Status != CallStatusActive || got.StartedBy != testCallerID {
		t.Fatalf("call state = %#v, want active %s call by caller", got, wantType)
	}
	if got.LiveKitRoomName != wantLiveKitRoomName(got.WorkspaceID, got.ID) {
		t.Fatalf("LiveKitRoomName = %q, want deterministic name", got.LiveKitRoomName)
	}
}

func assertJoin(t *testing.T, join LiveKitJoin, session CallSession) {
	t.Helper()
	wantIdentity := wantParticipantIdentity(session.WorkspaceID, testCallerID)
	if join.RoomName != wantLiveKitRoomName(session.WorkspaceID, session.ID) ||
		join.ParticipantIdentity != wantIdentity || join.Token == "" || join.URL == "" {
		t.Fatalf("LiveKitJoin = %#v, want room, identity, token, and url", join)
	}
}

func wantParticipantIdentity(workspaceID, userID uuid.UUID) string {
	return workspaceID.String() + ":" + userID.String()
}

func wantLiveKitRoomName(workspaceID, callID uuid.UUID) string {
	return "panda-" + workspaceID.String() + "-" + callID.String()
}

type fakeRoomRepository struct {
	directRoom        roompkg.Room
	getRoom           roompkg.Room
	getRoomErr        error
	ensureDirectCalls int
	getRoomCalls      int
}

func newFakeRoomRepository() *fakeRoomRepository {
	return &fakeRoomRepository{
		directRoom: roompkg.Room{ID: uuid.MustParse("66666666-6666-6666-6666-666666666666"), WorkspaceID: testWorkspaceID, Type: roompkg.RoomTypeDirect},
		getRoom:    roompkg.Room{ID: testGroupRoomID, WorkspaceID: testWorkspaceID, Type: roompkg.RoomTypeGroup},
	}
}

func (r *fakeRoomRepository) EnsureDirectRoom(_ context.Context, _, _, _ uuid.UUID) (roompkg.Room, error) {
	r.ensureDirectCalls++
	return r.directRoom, nil
}

func (r *fakeRoomRepository) GetRoomForMember(_ context.Context, _, _, _ uuid.UUID) (roompkg.Room, error) {
	r.getRoomCalls++
	if r.getRoomErr != nil {
		return roompkg.Room{}, r.getRoomErr
	}
	return r.getRoom, nil
}
