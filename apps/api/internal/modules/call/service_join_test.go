package call

import (
	"context"
	"errors"
	"testing"
)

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
