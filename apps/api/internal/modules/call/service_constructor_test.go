package call

import (
	"context"
	"testing"
	"time"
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
