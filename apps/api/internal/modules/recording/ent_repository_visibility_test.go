package recording

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestEntRepositoryGetVisibleRecordingFiltersWorkspaceRecordingAndMembership(t *testing.T) {
	repo, mock, cleanup := newRecordingEntRepositoryTest(t)
	defer cleanup()
	recording := completedRecording()
	userID := uuid.New()

	expectVisibleRecordingQuery(mock, recording.WorkspaceID, recording.ID, userID).
		WillReturnRows(addRecordingRow(expectRecordingRows(), recording))

	got, err := repo.GetVisibleRecording(context.Background(), recording.WorkspaceID, recording.ID, userID)
	if err != nil {
		t.Fatalf("GetVisibleRecording() error = %v", err)
	}
	if got.ID != recording.ID || got.Status != RecordingStatusCompleted {
		t.Fatalf("GetVisibleRecording() = %#v, want completed recording", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryGetVisibleRecordingMapsMissingToRecordingNotFound(t *testing.T) {
	repo, mock, cleanup := newRecordingEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	recordingID := uuid.New()
	userID := uuid.New()

	expectVisibleRecordingQuery(mock, workspaceID, recordingID, userID).
		WillReturnRows(expectRecordingRows())

	_, err := repo.GetVisibleRecording(context.Background(), workspaceID, recordingID, userID)
	if !errors.Is(err, ErrRecordingNotFound) {
		t.Fatalf("GetVisibleRecording() error = %v, want %v", err, ErrRecordingNotFound)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryListVisibleRecordingsFiltersWorkspaceCallAndMembership(t *testing.T) {
	repo, mock, cleanup := newRecordingEntRepositoryTest(t)
	defer cleanup()
	first := completedRecording()
	second := activeRecording()
	second.ID = uuid.New()
	userID := uuid.New()

	expectVisibleRecordingListQuery(mock, first.WorkspaceID, first.CallSessionID, userID).
		WillReturnRows(addRecordingRow(addRecordingRow(expectRecordingRows(), first), second))

	got, err := repo.ListVisibleRecordings(context.Background(), first.WorkspaceID, first.CallSessionID, userID)
	if err != nil {
		t.Fatalf("ListVisibleRecordings() error = %v", err)
	}
	if len(got) != 2 || got[0].ID != first.ID || got[1].ID != second.ID {
		t.Fatalf("ListVisibleRecordings() = %#v, want visible recordings in query order", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
