package recording

import (
	"context"
	"errors"
	"testing"

	callpkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
)

func TestStartRecordingCleansUpEgressWhenMarkActiveFails(t *testing.T) {
	env := newRecordingTestEnv()
	env.repo.markActiveErr = errRepositoryUnavailable
	service := env.service(t)

	_, err := service.StartRecording(context.Background(), testWorkspaceID, testCallID, testUserID)
	assertHiddenError(t, err, ErrRecordingStoreFailed, errRepositoryUnavailable)
	if env.egress.stopCalls != 1 || env.egress.lastStopID != testEgressID {
		t.Fatalf("StopRecording() calls = %d id = %q, want cleanup stop for %q",
			env.egress.stopCalls, env.egress.lastStopID, testEgressID)
	}
	if env.repo.markFailedCalls != 1 {
		t.Fatalf("MarkFailed() calls = %d, want 1", env.repo.markFailedCalls)
	}
	if got := env.repo.records[testRecordingID]; got.Status != RecordingStatusFailed {
		t.Fatalf("recording status = %q, want failed", got.Status)
	}
	assertOrder(t, env.order, []string{"create-starting", "start-egress", "mark-active", "stop-egress", "mark-failed"})
}

func TestListRecordingsAllowsEndedVisibleCall(t *testing.T) {
	env := newRecordingTestEnv()
	env.calls.session.Status = callpkg.CallStatusEnded
	env.repo.addRecording(completedRecording())
	service := env.service(t)

	got, err := service.ListRecordings(context.Background(), testWorkspaceID, testCallID, testUserID)
	if err != nil {
		t.Fatalf("ListRecordings() error = %v", err)
	}
	if len(got) != 1 || got[0].Status != RecordingStatusCompleted {
		t.Fatalf("ListRecordings() = %#v, want completed recording for ended call", got)
	}
	if env.calls.getCalls != 1 || env.calls.getActiveCalls != 0 {
		t.Fatalf("call lookups = visible:%d active:%d, want only visible lookup",
			env.calls.getCalls, env.calls.getActiveCalls)
	}
}

func TestUnexpectedDependencyErrorsAreHidden(t *testing.T) {
	tests := []struct {
		name      string
		run       func(*Service) error
		configure func(*recordingTestEnv)
		want      error
		hidden    error
	}{
		{
			name: "create starting",
			configure: func(env *recordingTestEnv) {
				env.repo.createErr = errRepositoryUnavailable
			},
			run: func(service *Service) error {
				_, err := service.StartRecording(context.Background(), testWorkspaceID, testCallID, testUserID)
				return err
			},
			want:   ErrRecordingStoreFailed,
			hidden: errRepositoryUnavailable,
		},
		{
			name: "stop egress",
			configure: func(env *recordingTestEnv) {
				env.repo.addRecording(activeRecording())
				env.egress.stopErr = errEgressUnavailable
			},
			run: func(service *Service) error {
				_, err := service.StopRecording(context.Background(), testWorkspaceID, testRecordingID, testUserID)
				return err
			},
			want:   ErrRecordingStopFailed,
			hidden: errEgressUnavailable,
		},
		{
			name: "sign playback",
			configure: func(env *recordingTestEnv) {
				env.repo.addRecording(completedRecording())
				env.signer.err = errSignerUnavailable
			},
			run: func(service *Service) error {
				_, err := service.GetRecordingPlaybackURL(context.Background(), testWorkspaceID, testRecordingID, testUserID)
				return err
			},
			want:   ErrPlaybackSignFailed,
			hidden: errSignerUnavailable,
		},
		{
			name: "list repository",
			configure: func(env *recordingTestEnv) {
				env.repo.listErr = errRepositoryUnavailable
			},
			run: func(service *Service) error {
				_, err := service.ListRecordings(context.Background(), testWorkspaceID, testCallID, testUserID)
				return err
			},
			want:   ErrRecordingStoreFailed,
			hidden: errRepositoryUnavailable,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newRecordingTestEnv()
			tt.configure(env)
			assertHiddenError(t, tt.run(env.service(t)), tt.want, tt.hidden)
		})
	}
}

func TestStopRecordingRejectsNonActiveStatuses(t *testing.T) {
	for _, status := range []string{RecordingStatusStarting, RecordingStatusFailed, RecordingStatusCompleted} {
		t.Run(status, func(t *testing.T) {
			env := newRecordingTestEnv()
			recording := activeRecording()
			recording.Status = status
			env.repo.addRecording(recording)
			service := env.service(t)

			_, err := service.StopRecording(context.Background(), testWorkspaceID, testRecordingID, testUserID)
			if !errors.Is(err, ErrRecordingNotActive) {
				t.Fatalf("StopRecording() error = %v, want %v", err, ErrRecordingNotActive)
			}
			if env.egress.stopCalls != 0 || env.repo.completeCalls != 0 {
				t.Fatalf("side effects = stop:%d complete:%d, want none", env.egress.stopCalls, env.repo.completeCalls)
			}
		})
	}
}

func assertHiddenError(t *testing.T, got error, want error, hidden error) {
	t.Helper()
	if !errors.Is(got, want) || errors.Is(got, hidden) {
		t.Fatalf("error = %v, want %v and not raw %v", got, want, hidden)
	}
}
