package call

import (
	"context"
	"testing"
)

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
