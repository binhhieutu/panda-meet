package recording

import (
	"context"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	entrecording "github.com/binhhieutu/panda-meet/apps/api/ent/recording"
	"github.com/google/uuid"
)

// EntRepository persists recording data through Ent.
type EntRepository struct {
	client *ent.Client
}

// NewEntRepository creates an Ent-backed recording repository.
func NewEntRepository(client *ent.Client) *EntRepository {
	return &EntRepository{client: client}
}

// CreateStarting creates a recording row before LiveKit egress starts.
func (r *EntRepository) CreateStarting(ctx context.Context, input CreateRecordingInput) (Recording, error) {
	rec, err := r.client.Recording.Create().
		SetID(input.ID).
		SetWorkspaceID(input.WorkspaceID).
		SetCallSessionID(input.CallSessionID).
		SetStatus(entrecording.StatusStarting).
		SetObjectKey(input.ObjectKey).
		SetStartedBy(input.StartedBy).
		SetStartedAt(input.StartedAt).
		Save(ctx)
	if err != nil {
		return Recording{}, err
	}
	return mapEntRecording(rec), nil
}

// MarkActive stores the egress ID and marks a workspace-scoped recording active.
func (r *EntRepository) MarkActive(ctx context.Context, input MarkRecordingActiveInput) (Recording, error) {
	affected, err := r.client.Recording.Update().
		Where(entrecording.WorkspaceID(input.WorkspaceID), entrecording.ID(input.RecordingID)).
		SetEgressID(input.EgressID).
		SetStatus(entrecording.StatusActive).
		Save(ctx)
	if err != nil {
		return Recording{}, err
	}
	if affected == 0 {
		return Recording{}, ErrRecordingNotFound
	}
	return loadScopedRecording(ctx, r.client, input.WorkspaceID, input.RecordingID)
}

// MarkFailed marks a workspace-scoped recording failed.
func (r *EntRepository) MarkFailed(ctx context.Context, input MarkRecordingFailedInput) error {
	affected, err := r.client.Recording.Update().
		Where(entrecording.WorkspaceID(input.WorkspaceID), entrecording.ID(input.RecordingID)).
		SetStatus(entrecording.StatusFailed).
		SetEndedAt(input.EndedAt).
		Save(ctx)
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrRecordingNotFound
	}
	return nil
}

// Complete marks an active workspace-scoped recording completed.
func (r *EntRepository) Complete(ctx context.Context, input CompleteRecordingInput) (Recording, error) {
	duration, err := durationSecondsToEnt(input.DurationSeconds)
	if err != nil {
		return Recording{}, err
	}
	affected, err := r.client.Recording.Update().
		Where(entrecording.WorkspaceID(input.WorkspaceID), entrecording.ID(input.RecordingID), entrecording.StatusEQ(entrecording.StatusActive)).
		SetStatus(entrecording.StatusCompleted).
		SetEndedAt(input.EndedAt).
		SetDurationSeconds(duration).
		Save(ctx)
	if err != nil {
		return Recording{}, err
	}
	if affected == 0 {
		return Recording{}, ErrRecordingNotFound
	}
	return loadScopedRecording(ctx, r.client, input.WorkspaceID, input.RecordingID)
}

// GetVisibleRecording loads one recording visible to a workspace room member.
func (r *EntRepository) GetVisibleRecording(ctx context.Context, workspaceID, recordingID, userID uuid.UUID) (Recording, error) {
	rec, err := scopedVisibleRecordingQuery(r.client, workspaceID, userID, entrecording.ID(recordingID)).Only(ctx)
	if err != nil {
		return Recording{}, mapEntRecordingNotFound(err)
	}
	return mapEntRecording(rec), nil
}

// ListVisibleRecordings lists call recordings visible to a workspace room member.
func (r *EntRepository) ListVisibleRecordings(ctx context.Context, workspaceID, callSessionID, userID uuid.UUID) ([]Recording, error) {
	rows, err := scopedVisibleRecordingQuery(r.client, workspaceID, userID, entrecording.CallSessionID(callSessionID)).All(ctx)
	if err != nil {
		return nil, err
	}
	recordings := make([]Recording, 0, len(rows))
	for _, row := range rows {
		recordings = append(recordings, mapEntRecording(row))
	}
	return recordings, nil
}
