package recording

import (
	"context"
	"errors"
	"reflect"
	"testing"

	callpkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
)

func TestStartRecordingCreatesStartingRowStartsEgressAndMarksActive(t *testing.T) {
	env := newRecordingTestEnv()
	service := env.service(t)

	got, err := service.StartRecording(context.Background(), testWorkspaceID, testCallID, testUserID)
	if err != nil {
		t.Fatalf("StartRecording() error = %v", err)
	}

	assertRecordingIdentity(t, got)
	if got.Status != RecordingStatusActive || stringValue(got.EgressID) != testEgressID {
		t.Fatalf("StartRecording() = %#v, want active recording with egress id", got)
	}
	if stringValue(got.ObjectKey) != testObjectKey {
		t.Fatalf("ObjectKey = %q, want %q", stringValue(got.ObjectKey), testObjectKey)
	}
	if env.calls.getActiveCalls != 1 || env.repo.createCalls != 1 || env.egress.startCalls != 1 || env.repo.markActiveCalls != 1 {
		t.Fatalf("calls = lookup:%d create:%d egress:%d active:%d, want all 1",
			env.calls.getActiveCalls, env.repo.createCalls, env.egress.startCalls, env.repo.markActiveCalls)
	}
	if env.egress.lastStart.RoomName != testLiveKitRoom || env.egress.lastStart.ObjectKey != testObjectKey {
		t.Fatalf("egress input = %#v, want room/object key", env.egress.lastStart)
	}
	assertOrder(t, env.order, []string{"create-starting", "start-egress", "mark-active"})
}

func TestStartRecordingMarksFailedWhenEgressStartFails(t *testing.T) {
	env := newRecordingTestEnv()
	env.egress.startErr = errEgressUnavailable
	service := env.service(t)

	_, err := service.StartRecording(context.Background(), testWorkspaceID, testCallID, testUserID)
	if !errors.Is(err, ErrRecordingStartFailed) || errors.Is(err, errEgressUnavailable) {
		t.Fatalf("StartRecording() error = %v, want hidden %v", err, ErrRecordingStartFailed)
	}
	if env.repo.markFailedCalls != 1 || env.repo.markActiveCalls != 0 {
		t.Fatalf("mark failed calls = %d active calls = %d, want failed once and no active mark",
			env.repo.markFailedCalls, env.repo.markActiveCalls)
	}
	failed := env.repo.records[testRecordingID]
	if failed.Status != RecordingStatusFailed || failed.EndedAt == nil || !failed.EndedAt.Equal(testStartedAt) {
		t.Fatalf("failed recording = %#v, want failed with current ended_at", failed)
	}
	assertOrder(t, env.order, []string{"create-starting", "start-egress", "mark-failed"})
}

func TestStopRecordingStopsEgressAndCompletesWithDuration(t *testing.T) {
	env := newRecordingTestEnv()
	env.now = testEndedAt
	active := env.repo.addRecording(activeRecording())
	service := env.service(t)

	got, err := service.StopRecording(context.Background(), testWorkspaceID, active.ID, testUserID)
	if err != nil {
		t.Fatalf("StopRecording() error = %v", err)
	}

	if env.egress.stopCalls != 1 || env.egress.lastStopID != testEgressID {
		t.Fatalf("StopRecording() stopped %d times with %q, want egress %q once",
			env.egress.stopCalls, env.egress.lastStopID, testEgressID)
	}
	if got.Status != RecordingStatusCompleted || got.EndedAt == nil || !got.EndedAt.Equal(testEndedAt) {
		t.Fatalf("StopRecording() = %#v, want completed at test end time", got)
	}
	if got.DurationSeconds == nil || *got.DurationSeconds != 3600 {
		t.Fatalf("DurationSeconds = %v, want 3600", got.DurationSeconds)
	}
}

func TestListRecordingsRequiresCallLookupBeforeRepositoryList(t *testing.T) {
	env := newRecordingTestEnv()
	env.repo.addRecording(activeRecording())
	service := env.service(t)

	got, err := service.ListRecordings(context.Background(), testWorkspaceID, testCallID, testUserID)
	if err != nil {
		t.Fatalf("ListRecordings() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != testRecordingID {
		t.Fatalf("ListRecordings() = %#v, want seeded recording", got)
	}
	if env.calls.getCalls != 1 || env.calls.getActiveCalls != 0 || env.repo.listCalls != 1 {
		t.Fatalf("calls = visible:%d active:%d list:%d, want visible lookup then list",
			env.calls.getCalls, env.calls.getActiveCalls, env.repo.listCalls)
	}

	for _, tt := range []struct {
		callErr error
		wantErr error
	}{{callpkg.ErrForbidden, ErrForbidden}, {callpkg.ErrCallNotFound, ErrCallNotFound}, {callpkg.ErrCallEnded, ErrCallEnded}} {
		env = newRecordingTestEnv()
		env.calls.getActiveErr = tt.callErr
		env.calls.getErr = tt.callErr
		service = env.service(t)
		if _, err := service.ListRecordings(context.Background(), testWorkspaceID, testCallID, testUserID); !errors.Is(err, tt.wantErr) {
			t.Fatalf("ListRecordings() error = %v, want %v", err, tt.wantErr)
		}
		if env.repo.listCalls != 0 {
			t.Fatalf("ListRecordings() list calls = %d, want 0 after failed lookup", env.repo.listCalls)
		}
	}
}

func TestGetRecordingPlaybackURLSignsReadyVisibleRecording(t *testing.T) {
	env := newRecordingTestEnv()
	env.repo.addRecording(completedRecording())
	service := env.service(t)

	got, err := service.GetRecordingPlaybackURL(context.Background(), testWorkspaceID, testRecordingID, testUserID)
	if err != nil {
		t.Fatalf("GetRecordingPlaybackURL() error = %v", err)
	}
	if got != testPlaybackURL || env.signer.lastObjectKey != testObjectKey {
		t.Fatalf("playback url = %q object key = %q, want signer url for object key", got, env.signer.lastObjectKey)
	}
}

func TestGetRecordingPlaybackURLRejectsRecordingWithoutObjectKey(t *testing.T) {
	env := newRecordingTestEnv()
	ready := completedRecording()
	ready.ObjectKey = nil
	env.repo.addRecording(ready)
	service := env.service(t)

	_, err := service.GetRecordingPlaybackURL(context.Background(), testWorkspaceID, testRecordingID, testUserID)
	if !errors.Is(err, ErrPlaybackNotReady) {
		t.Fatalf("GetRecordingPlaybackURL() error = %v, want %v", err, ErrPlaybackNotReady)
	}
	if env.signer.playbackCalls != 0 {
		t.Fatalf("PlaybackURL() calls = %d, want 0", env.signer.playbackCalls)
	}
}

func TestNewServiceRejectsMissingDependencies(t *testing.T) {
	env := newRecordingTestEnv()
	var nilRepo *fakeRecordingRepository
	var nilCalls *fakeCallLookup
	var nilEgress *fakeEgressClient
	var nilSigner *fakeStorageSigner
	tests := []struct {
		name   string
		config ServiceConfig
	}{
		{name: "repository", config: ServiceConfig{Calls: env.calls, Egress: env.egress, Signer: env.signer, Storage: testStorage}},
		{name: "typed nil repository", config: ServiceConfig{Repository: nilRepo, Calls: env.calls, Egress: env.egress, Signer: env.signer, Storage: testStorage}},
		{name: "call lookup", config: ServiceConfig{Repository: env.repo, Egress: env.egress, Signer: env.signer, Storage: testStorage}},
		{name: "typed nil call lookup", config: ServiceConfig{Repository: env.repo, Calls: nilCalls, Egress: env.egress, Signer: env.signer, Storage: testStorage}},
		{name: "egress", config: ServiceConfig{Repository: env.repo, Calls: env.calls, Signer: env.signer, Storage: testStorage}},
		{name: "typed nil egress", config: ServiceConfig{Repository: env.repo, Calls: env.calls, Egress: nilEgress, Signer: env.signer, Storage: testStorage}},
		{name: "signer", config: ServiceConfig{Repository: env.repo, Calls: env.calls, Egress: env.egress, Storage: testStorage}},
		{name: "typed nil signer", config: ServiceConfig{Repository: env.repo, Calls: env.calls, Egress: env.egress, Signer: nilSigner, Storage: testStorage}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewService(tt.config); err == nil {
				t.Fatalf("NewService() error = nil, want dependency error")
			}
		})
	}
}

func assertRecordingIdentity(t *testing.T, got Recording) {
	t.Helper()
	if got.ID != testRecordingID || got.WorkspaceID != testWorkspaceID || got.CallSessionID != testCallID || got.StartedBy != testUserID {
		t.Fatalf("recording identity = %#v, want test ids", got)
	}
	if !got.StartedAt.Equal(testStartedAt) {
		t.Fatalf("StartedAt = %v, want %v", got.StartedAt, testStartedAt)
	}
}

func assertOrder(t *testing.T, got *[]string, want []string) {
	t.Helper()
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("order = %#v, want %#v", *got, want)
	}
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
