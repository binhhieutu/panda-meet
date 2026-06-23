package recording

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestEntRepositoryCreateStartingPersistsStartingRecording(t *testing.T) {
	repo, mock, cleanup := newRecordingEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	callID := uuid.New()
	recordingID := uuid.New()
	startedBy := uuid.New()
	objectKey := "recordings/workspace/call/recording.mp4"

	mock.ExpectExec(`INSERT INTO "recordings"`).
		WithArgs(RecordingStatusStarting, objectKey, entRecordingTestNow, workspaceID, callID, startedBy, recordingID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	got, err := repo.CreateStarting(context.Background(), CreateRecordingInput{
		ID:            recordingID,
		WorkspaceID:   workspaceID,
		CallSessionID: callID,
		ObjectKey:     objectKey,
		StartedBy:     startedBy,
		StartedAt:     entRecordingTestNow,
	})
	if err != nil {
		t.Fatalf("CreateStarting() error = %v", err)
	}
	if got.ID != recordingID || got.WorkspaceID != workspaceID || got.CallSessionID != callID || got.StartedBy != startedBy {
		t.Fatalf("CreateStarting() = %#v, want identity preserved", got)
	}
	if got.Status != RecordingStatusStarting || stringValue(got.ObjectKey) != objectKey || !got.StartedAt.Equal(entRecordingTestNow) {
		t.Fatalf("CreateStarting() = %#v, want starting row with object key and started_at", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryMarkActiveScopesByWorkspaceAndRecordingID(t *testing.T) {
	repo, mock, cleanup := newRecordingEntRepositoryTest(t)
	defer cleanup()
	recording := activeRecording()
	egressID := "egress-live"
	recording.EgressID = stringPointer(egressID)
	recording.StartedAt = entRecordingTestNow

	expectScopedRecordingUpdate(mock, recording.WorkspaceID, recording.ID, `.*"egress_id".*, .*"status".*`, egressID, RecordingStatusActive).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectScopedRecordingQuery(mock, recording.WorkspaceID, recording.ID).
		WillReturnRows(addRecordingRow(expectRecordingRows(), recording))

	got, err := repo.MarkActive(context.Background(), MarkRecordingActiveInput{
		WorkspaceID: recording.WorkspaceID,
		RecordingID: recording.ID,
		EgressID:    egressID,
		ActivatedAt: entRecordingTestNow,
	})
	if err != nil {
		t.Fatalf("MarkActive() error = %v", err)
	}
	if got.Status != RecordingStatusActive || stringValue(got.EgressID) != egressID {
		t.Fatalf("MarkActive() = %#v, want active with egress id", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryMarkFailedScopesByWorkspaceAndRecordingID(t *testing.T) {
	repo, mock, cleanup := newRecordingEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	recordingID := uuid.New()
	endedAt := entRecordingTestNow.Add(2)

	mock.ExpectExec(`UPDATE "recordings" SET .*"status".*, .*"ended_at".* WHERE .*"workspace_id".* AND .*"id"`).
		WithArgs(RecordingStatusFailed, endedAt, workspaceID, recordingID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.MarkFailed(context.Background(), MarkRecordingFailedInput{WorkspaceID: workspaceID, RecordingID: recordingID, EndedAt: endedAt}); err != nil {
		t.Fatalf("MarkFailed() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryCompleteOnlyCompletesActiveRecording(t *testing.T) {
	repo, mock, cleanup := newRecordingEntRepositoryTest(t)
	defer cleanup()
	recording := completedRecording()
	recording.StartedAt = entRecordingTestNow
	duration := int64(42)
	recording.DurationSeconds = &duration

	expectActiveScopedRecordingUpdate(mock, recording.WorkspaceID, recording.ID, `.*"status".*, .*"ended_at".*, .*"duration_seconds".*`, RecordingStatusCompleted, *recording.EndedAt, int(duration)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectScopedRecordingQuery(mock, recording.WorkspaceID, recording.ID).
		WillReturnRows(addRecordingRow(expectRecordingRows(), recording))

	got, err := repo.Complete(context.Background(), CompleteRecordingInput{
		WorkspaceID:     recording.WorkspaceID,
		RecordingID:     recording.ID,
		EndedAt:         *recording.EndedAt,
		DurationSeconds: duration,
	})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if got.Status != RecordingStatusCompleted || got.DurationSeconds == nil || *got.DurationSeconds != duration {
		t.Fatalf("Complete() = %#v, want completed recording with duration", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
