package recording

import (
	"context"
	"errors"
	"strings"
	"time"

	callpkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
	platformlivekit "github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
	platformstorage "github.com/binhhieutu/panda-meet/apps/api/internal/platform/storage"
	"github.com/google/uuid"
)

// ServiceConfig contains dependencies for Service.
type ServiceConfig struct {
	Repository Repository
	Calls      CallLookup
	Egress     EgressClient
	Signer     StorageSigner
	Storage    platformstorage.Config
	Now        func() time.Time
	NewID      func() uuid.UUID
}

// Service coordinates recording use cases.
type Service struct {
	repository Repository
	calls      CallLookup
	egress     EgressClient
	signer     StorageSigner
	storage    platformstorage.Config
	now        func() time.Time
	newID      func() uuid.UUID
}

// NewService validates dependencies and creates a recording service.
func NewService(config ServiceConfig) (*Service, error) {
	if isNilDependency(config.Repository) {
		return nil, errors.New("recording repository is required")
	}
	if isNilDependency(config.Calls) {
		return nil, errors.New("recording call lookup is required")
	}
	if isNilDependency(config.Egress) {
		return nil, errors.New("recording egress client is required")
	}
	if isNilDependency(config.Signer) {
		return nil, errors.New("recording storage signer is required")
	}
	if err := config.Storage.Validate(); err != nil {
		return nil, err
	}
	now := config.Now
	if now == nil {
		now = time.Now
	}
	newID := config.NewID
	if newID == nil {
		newID = uuid.New
	}
	return &Service{
		repository: config.Repository,
		calls:      config.Calls,
		egress:     config.Egress,
		signer:     config.Signer,
		storage:    config.Storage,
		now:        now,
		newID:      newID,
	}, nil
}

// StartRecording starts LiveKit egress for an active call visible to a member.
func (s *Service) StartRecording(ctx context.Context, workspaceID, callID, userID uuid.UUID) (Recording, error) {
	if hasNilID(workspaceID, callID, userID) {
		return Recording{}, ErrInvalidArgument
	}
	session, err := s.calls.GetActiveCallForMember(ctx, workspaceID, callID, userID)
	if err != nil {
		return Recording{}, mapCallLookupError(err)
	}
	if session.Status != "" && session.Status != callpkg.CallStatusActive {
		return Recording{}, ErrCallEnded
	}
	recordingID := s.newID()
	if recordingID == uuid.Nil {
		return Recording{}, ErrInvalidArgument
	}
	startedAt := s.now().UTC()
	objectKey := recordingObjectKey(workspaceID, callID, recordingID)
	if _, err := s.repository.CreateStarting(ctx, CreateRecordingInput{
		ID: recordingID, WorkspaceID: workspaceID, CallSessionID: callID,
		ObjectKey: objectKey, StartedBy: userID, StartedAt: startedAt,
	}); err != nil {
		return Recording{}, mapRecordingError(err)
	}
	result, err := s.egress.StartRoomCompositeRecording(ctx, platformlivekit.EgressStartInput{
		RoomName: liveKitRoomName(session, workspaceID, callID), ObjectKey: objectKey, Storage: s.storage,
	})
	if err != nil {
		_ = s.repository.MarkFailed(ctx, MarkRecordingFailedInput{WorkspaceID: workspaceID, RecordingID: recordingID, EndedAt: startedAt})
		return Recording{}, ErrRecordingStartFailed
	}
	egressID := strings.TrimSpace(result.EgressID)
	if egressID == "" {
		_ = s.repository.MarkFailed(ctx, MarkRecordingFailedInput{WorkspaceID: workspaceID, RecordingID: recordingID, EndedAt: s.now().UTC()})
		return Recording{}, ErrRecordingStartFailed
	}
	recording, err := s.repository.MarkActive(ctx, MarkRecordingActiveInput{
		WorkspaceID: workspaceID, RecordingID: recordingID, EgressID: egressID, ActivatedAt: s.now().UTC(),
	})
	if err != nil {
		_ = s.egress.StopRecording(ctx, egressID)
		_ = s.repository.MarkFailed(ctx, MarkRecordingFailedInput{WorkspaceID: workspaceID, RecordingID: recordingID, EndedAt: s.now().UTC()})
		return Recording{}, mapRecordingError(err)
	}
	return recording, nil
}

// StopRecording stops egress when present and marks a visible recording completed.
func (s *Service) StopRecording(ctx context.Context, workspaceID, recordingID, userID uuid.UUID) (Recording, error) {
	if hasNilID(workspaceID, recordingID, userID) {
		return Recording{}, ErrInvalidArgument
	}
	recording, err := s.repository.GetVisibleRecording(ctx, workspaceID, recordingID, userID)
	if err != nil {
		return Recording{}, mapRecordingError(err)
	}
	if recording.Status != RecordingStatusActive {
		return Recording{}, ErrRecordingNotActive
	}
	if egressID := strings.TrimSpace(optionalString(recording.EgressID)); egressID != "" {
		if err := s.egress.StopRecording(ctx, egressID); err != nil {
			return Recording{}, ErrRecordingStopFailed
		}
	}
	endedAt := s.now().UTC()
	duration := int64(endedAt.Sub(recording.StartedAt).Seconds())
	if duration < 0 {
		duration = 0
	}
	recording, err = s.repository.Complete(ctx, CompleteRecordingInput{
		WorkspaceID: workspaceID, RecordingID: recordingID, EndedAt: endedAt, DurationSeconds: duration,
	})
	if err != nil {
		return Recording{}, mapRecordingError(err)
	}
	return recording, nil
}

// ListRecordings returns recordings for a call visible to a member.
func (s *Service) ListRecordings(ctx context.Context, workspaceID, callID, userID uuid.UUID) ([]Recording, error) {
	if hasNilID(workspaceID, callID, userID) {
		return nil, ErrInvalidArgument
	}
	if _, err := s.calls.GetCallForMember(ctx, workspaceID, callID, userID); err != nil {
		return nil, mapCallLookupError(err)
	}
	recordings, err := s.repository.ListVisibleRecordings(ctx, workspaceID, callID, userID)
	if err != nil {
		return nil, mapRecordingError(err)
	}
	return recordings, nil
}

// GetRecordingPlaybackURL returns a signed playback URL for a visible recording.
func (s *Service) GetRecordingPlaybackURL(ctx context.Context, workspaceID, recordingID, userID uuid.UUID) (string, error) {
	if hasNilID(workspaceID, recordingID, userID) {
		return "", ErrInvalidArgument
	}
	recording, err := s.repository.GetVisibleRecording(ctx, workspaceID, recordingID, userID)
	if err != nil {
		return "", mapRecordingError(err)
	}
	objectKey := strings.TrimSpace(optionalString(recording.ObjectKey))
	if objectKey == "" {
		return "", ErrPlaybackNotReady
	}
	url, err := s.signer.PlaybackURL(ctx, objectKey)
	if err != nil {
		return "", ErrPlaybackSignFailed
	}
	return url, nil
}
