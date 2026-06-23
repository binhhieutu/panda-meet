package recording

import (
	"context"
	"errors"
	"testing"
)

func TestStartRecordingMapsUnexpectedCallLookupError(t *testing.T) {
	env := newRecordingTestEnv()
	internalErr := errors.New("database exploded")
	env.calls.getActiveErr = internalErr
	service := env.service(t)

	_, err := service.StartRecording(context.Background(), testWorkspaceID, testCallID, testUserID)
	if !errors.Is(err, ErrCallLookupFailed) {
		t.Fatalf("StartRecording() error = %v, want %v", err, ErrCallLookupFailed)
	}
	if errors.Is(err, internalErr) {
		t.Fatalf("StartRecording() leaked internal error %v", err)
	}
}

func TestListRecordingsMapsUnexpectedCallLookupError(t *testing.T) {
	env := newRecordingTestEnv()
	internalErr := errors.New("database exploded")
	env.calls.getActiveErr = internalErr
	service := env.service(t)

	_, err := service.ListRecordings(context.Background(), testWorkspaceID, testCallID, testUserID)
	if !errors.Is(err, ErrCallLookupFailed) {
		t.Fatalf("ListRecordings() error = %v, want %v", err, ErrCallLookupFailed)
	}
	if errors.Is(err, internalErr) {
		t.Fatalf("ListRecordings() leaked internal error %v", err)
	}
}
