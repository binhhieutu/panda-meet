package recording

import (
	"context"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	entcallsession "github.com/binhhieutu/panda-meet/apps/api/ent/callsession"
	"github.com/binhhieutu/panda-meet/apps/api/ent/predicate"
	entrecording "github.com/binhhieutu/panda-meet/apps/api/ent/recording"
	entroom "github.com/binhhieutu/panda-meet/apps/api/ent/room"
	entroommember "github.com/binhhieutu/panda-meet/apps/api/ent/roommember"
	"github.com/google/uuid"
)

func scopedVisibleRecordingQuery(client *ent.Client, workspaceID, userID uuid.UUID, extra ...predicate.Recording) *ent.RecordingQuery {
	predicates := []predicate.Recording{entrecording.WorkspaceID(workspaceID)}
	predicates = append(predicates, extra...)
	predicates = append(predicates, visibleRecordingCallPredicate(workspaceID, userID))
	return scopedRecordingQuery(client, predicates...)
}

func scopedRecordingQuery(client *ent.Client, predicates ...predicate.Recording) *ent.RecordingQuery {
	return client.Recording.Query().
		Select(recordingProjectionFields()...).
		Where(predicates...)
}

func loadScopedRecording(ctx context.Context, client *ent.Client, workspaceID, recordingID uuid.UUID) (Recording, error) {
	rec, err := scopedRecordingQuery(client, entrecording.WorkspaceID(workspaceID), entrecording.ID(recordingID)).Only(ctx)
	if err != nil {
		return Recording{}, mapEntRecordingNotFound(err)
	}
	return mapEntRecording(rec), nil
}

func visibleRecordingCallPredicate(workspaceID, userID uuid.UUID) predicate.Recording {
	return entrecording.HasCallSessionWith(
		entcallsession.WorkspaceID(workspaceID),
		entcallsession.HasRoomWith(
			entroom.WorkspaceID(workspaceID),
			entroom.HasRoomMembersWith(entroommember.UserID(userID)),
		),
	)
}

func recordingProjectionFields() []string {
	return []string{
		entrecording.FieldID,
		entrecording.FieldWorkspaceID,
		entrecording.FieldCallSessionID,
		entrecording.FieldEgressID,
		entrecording.FieldStatus,
		entrecording.FieldObjectKey,
		entrecording.FieldStartedBy,
		entrecording.FieldStartedAt,
		entrecording.FieldEndedAt,
		entrecording.FieldDurationSeconds,
	}
}

func mapEntRecording(rec *ent.Recording) Recording {
	var duration *int64
	if rec.DurationSeconds != nil {
		value := int64(*rec.DurationSeconds)
		duration = &value
	}
	return Recording{
		ID:              rec.ID,
		WorkspaceID:     rec.WorkspaceID,
		CallSessionID:   rec.CallSessionID,
		EgressID:        rec.EgressID,
		Status:          string(rec.Status),
		ObjectKey:       rec.ObjectKey,
		StartedBy:       rec.StartedBy,
		StartedAt:       rec.StartedAt,
		EndedAt:         rec.EndedAt,
		DurationSeconds: duration,
	}
}

func mapEntRecordingNotFound(err error) error {
	if ent.IsNotFound(err) {
		return ErrRecordingNotFound
	}
	return err
}

func durationSecondsToEnt(value int64) (int, error) {
	if value < 0 || value > int64(^uint(0)>>1) {
		return 0, ErrInvalidArgument
	}
	return int(value), nil
}
