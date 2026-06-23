package recording

import (
	"context"

	callpkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
	platformlivekit "github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
	"github.com/google/uuid"
)

type fakeCallLookup struct {
	session        callpkg.CallSession
	getActiveErr   error
	getErr         error
	getActiveCalls int
	getCalls       int
}

func (l *fakeCallLookup) GetActiveCallForMember(_ context.Context, workspaceID, callID, userID uuid.UUID) (callpkg.CallSession, error) {
	l.getActiveCalls++
	if l.getActiveErr != nil {
		return callpkg.CallSession{}, l.getActiveErr
	}
	if workspaceID != testWorkspaceID || callID != testCallID || userID != testUserID {
		return callpkg.CallSession{}, callpkg.ErrCallNotFound
	}
	if l.session.Status == callpkg.CallStatusEnded {
		return callpkg.CallSession{}, callpkg.ErrCallEnded
	}
	return l.session, nil
}

func (l *fakeCallLookup) GetCallForMember(_ context.Context, workspaceID, callID, userID uuid.UUID) (callpkg.CallSession, error) {
	l.getCalls++
	if l.getErr != nil {
		return callpkg.CallSession{}, l.getErr
	}
	if workspaceID != testWorkspaceID || callID != testCallID || userID != testUserID {
		return callpkg.CallSession{}, callpkg.ErrCallNotFound
	}
	return l.session, nil
}

type fakeEgressClient struct {
	egressID, lastStopID  string
	startErr, stopErr     error
	startCalls, stopCalls int
	lastStart             platformlivekit.EgressStartInput
	order                 *[]string
}

func (c *fakeEgressClient) StartRoomCompositeRecording(_ context.Context, input platformlivekit.EgressStartInput) (platformlivekit.EgressStartResult, error) {
	c.startCalls++
	c.lastStart = input
	*c.order = append(*c.order, "start-egress")
	if c.startErr != nil {
		return platformlivekit.EgressStartResult{}, c.startErr
	}
	return platformlivekit.EgressStartResult{EgressID: c.egressID}, nil
}

func (c *fakeEgressClient) StopRecording(_ context.Context, egressID string) error {
	c.stopCalls++
	c.lastStopID = egressID
	*c.order = append(*c.order, "stop-egress")
	if c.stopErr != nil {
		return c.stopErr
	}
	return nil
}

type fakeStorageSigner struct {
	url, lastObjectKey string
	playbackCalls      int
	err                error
}

func (s *fakeStorageSigner) PlaybackURL(_ context.Context, objectKey string) (string, error) {
	s.playbackCalls++
	s.lastObjectKey = objectKey
	if s.err != nil {
		return "", s.err
	}
	return s.url, nil
}

type fakeRecordingRepository struct {
	records                                                      map[uuid.UUID]Recording
	createCalls, markActiveCalls, markFailedCalls, completeCalls int
	getCalls, listCalls                                          int
	createErr, markActiveErr, markFailedErr, completeErr, getErr error
	listErr                                                      error
	order                                                        *[]string
}

func newFakeRecordingRepository(order *[]string) *fakeRecordingRepository {
	return &fakeRecordingRepository{records: make(map[uuid.UUID]Recording), order: order}
}

func (r *fakeRecordingRepository) addRecording(recording Recording) Recording {
	r.records[recording.ID] = recording
	return recording
}

func (r *fakeRecordingRepository) CreateStarting(_ context.Context, input CreateRecordingInput) (Recording, error) {
	r.createCalls++
	if r.createErr != nil {
		return Recording{}, r.createErr
	}
	*r.order = append(*r.order, "create-starting")
	return r.addRecording(Recording{ID: input.ID, WorkspaceID: input.WorkspaceID, CallSessionID: input.CallSessionID, Status: RecordingStatusStarting, ObjectKey: stringPointer(input.ObjectKey), StartedBy: input.StartedBy, StartedAt: input.StartedAt}), nil
}

func (r *fakeRecordingRepository) MarkActive(_ context.Context, input MarkRecordingActiveInput) (Recording, error) {
	r.markActiveCalls++
	*r.order = append(*r.order, "mark-active")
	if r.markActiveErr != nil {
		return Recording{}, r.markActiveErr
	}
	recording := r.records[input.RecordingID]
	recording.Status = RecordingStatusActive
	recording.EgressID = stringPointer(input.EgressID)
	r.records[input.RecordingID] = recording
	return recording, nil
}

func (r *fakeRecordingRepository) MarkFailed(_ context.Context, input MarkRecordingFailedInput) error {
	r.markFailedCalls++
	*r.order = append(*r.order, "mark-failed")
	if r.markFailedErr != nil {
		return r.markFailedErr
	}
	recording := r.records[input.RecordingID]
	recording.Status = RecordingStatusFailed
	recording.EndedAt = &input.EndedAt
	r.records[input.RecordingID] = recording
	return nil
}

func (r *fakeRecordingRepository) Complete(_ context.Context, input CompleteRecordingInput) (Recording, error) {
	r.completeCalls++
	if r.completeErr != nil {
		return Recording{}, r.completeErr
	}
	recording := r.records[input.RecordingID]
	recording.Status = RecordingStatusCompleted
	recording.EndedAt = &input.EndedAt
	recording.DurationSeconds = &input.DurationSeconds
	r.records[input.RecordingID] = recording
	return recording, nil
}

func (r *fakeRecordingRepository) GetVisibleRecording(_ context.Context, workspaceID, recordingID, _ uuid.UUID) (Recording, error) {
	r.getCalls++
	if r.getErr != nil {
		return Recording{}, r.getErr
	}
	recording, ok := r.records[recordingID]
	if !ok || recording.WorkspaceID != workspaceID {
		return Recording{}, ErrRecordingNotFound
	}
	return recording, nil
}

func (r *fakeRecordingRepository) ListVisibleRecordings(_ context.Context, workspaceID, callID, _ uuid.UUID) ([]Recording, error) {
	r.listCalls++
	if r.listErr != nil {
		return nil, r.listErr
	}
	recordings := make([]Recording, 0, len(r.records))
	for _, recording := range r.records {
		if recording.WorkspaceID == workspaceID && recording.CallSessionID == callID {
			recordings = append(recordings, recording)
		}
	}
	return recordings, nil
}
