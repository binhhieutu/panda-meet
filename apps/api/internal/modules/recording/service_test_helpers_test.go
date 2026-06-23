package recording

import (
	"context"
	"errors"
	"testing"
	"time"

	callpkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
	platformlivekit "github.com/binhhieutu/panda-meet/apps/api/internal/platform/livekit"
	platformstorage "github.com/binhhieutu/panda-meet/apps/api/internal/platform/storage"
	"github.com/google/uuid"
)

var (
	testWorkspaceID      = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testUserID           = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	testCallID           = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	testRecordingID      = uuid.MustParse("44444444-4444-4444-4444-444444444444")
	testStartedAt        = time.Date(2026, 6, 23, 10, 0, 0, 0, time.UTC)
	testEndedAt          = time.Date(2026, 6, 23, 11, 0, 0, 0, time.UTC)
	testEgressID         = "egress-123"
	testLiveKitRoom      = "room-alpha"
	testPlaybackURL      = "https://storage.panda.test/panda-recordings/recording.mp4"
	testObjectKey        = "recordings/11111111-1111-1111-1111-111111111111/33333333-3333-3333-3333-333333333333/44444444-4444-4444-4444-444444444444.mp4"
	testStorage          = platformstorage.Config{Endpoint: "http://minio:9000", PublicEndpoint: "http://127.0.0.1:9000", Region: "us-east-1", Bucket: "panda-recordings", AccessKey: "pandaadmin", SecretKey: "PandaMeet123!", ForcePathStyle: true, PresignTTL: 15 * time.Minute}
	errEgressUnavailable = errors.New("egress unavailable")
)

type recordingTestEnv struct {
	repo   *fakeRecordingRepository
	calls  *fakeCallLookup
	egress *fakeEgressClient
	signer *fakeStorageSigner
	now    time.Time
	order  *[]string
}

func newRecordingTestEnv() *recordingTestEnv {
	order := []string{}
	return &recordingTestEnv{
		repo:   newFakeRecordingRepository(&order),
		calls:  &fakeCallLookup{session: activeCall()},
		egress: &fakeEgressClient{egressID: testEgressID, order: &order},
		signer: &fakeStorageSigner{url: testPlaybackURL},
		now:    testStartedAt,
		order:  &order,
	}
}

func (e *recordingTestEnv) service(t *testing.T) *Service {
	t.Helper()
	service, err := NewService(ServiceConfig{Repository: e.repo, Calls: e.calls, Egress: e.egress, Signer: e.signer, Storage: testStorage, NewID: func() uuid.UUID { return testRecordingID }, Now: func() time.Time { return e.now }})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	return service
}

func activeCall() callpkg.CallSession {
	return callpkg.CallSession{ID: testCallID, WorkspaceID: testWorkspaceID, LiveKitRoomName: testLiveKitRoom, Status: callpkg.CallStatusActive}
}

func activeRecording() Recording {
	return Recording{ID: testRecordingID, WorkspaceID: testWorkspaceID, CallSessionID: testCallID, EgressID: stringPointer(testEgressID), Status: RecordingStatusActive, ObjectKey: stringPointer(testObjectKey), StartedBy: testUserID, StartedAt: testStartedAt}
}

func completedRecording() Recording {
	duration := int64(3600)
	return Recording{ID: testRecordingID, WorkspaceID: testWorkspaceID, CallSessionID: testCallID, EgressID: stringPointer(testEgressID), Status: RecordingStatusCompleted, ObjectKey: stringPointer(testObjectKey), StartedBy: testUserID, StartedAt: testStartedAt, EndedAt: &testEndedAt, DurationSeconds: &duration}
}

func stringPointer(value string) *string { return &value }

type fakeCallLookup struct {
	session        callpkg.CallSession
	getActiveErr   error
	getActiveCalls int
}

func (l *fakeCallLookup) GetActiveCallForMember(_ context.Context, workspaceID, callID, userID uuid.UUID) (callpkg.CallSession, error) {
	l.getActiveCalls++
	if l.getActiveErr != nil {
		return callpkg.CallSession{}, l.getActiveErr
	}
	if workspaceID != testWorkspaceID || callID != testCallID || userID != testUserID {
		return callpkg.CallSession{}, callpkg.ErrCallNotFound
	}
	return l.session, nil
}

type fakeEgressClient struct {
	egressID, lastStopID  string
	startErr              error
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
	return nil
}

type fakeStorageSigner struct {
	url, lastObjectKey string
	playbackCalls      int
}

func (s *fakeStorageSigner) PlaybackURL(_ context.Context, objectKey string) (string, error) {
	s.playbackCalls++
	s.lastObjectKey = objectKey
	return s.url, nil
}

type fakeRecordingRepository struct {
	records                                                            map[uuid.UUID]Recording
	createCalls, markActiveCalls, markFailedCalls, getCalls, listCalls int
	order                                                              *[]string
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
	*r.order = append(*r.order, "create-starting")
	return r.addRecording(Recording{ID: input.ID, WorkspaceID: input.WorkspaceID, CallSessionID: input.CallSessionID, Status: RecordingStatusStarting, ObjectKey: stringPointer(input.ObjectKey), StartedBy: input.StartedBy, StartedAt: input.StartedAt}), nil
}

func (r *fakeRecordingRepository) MarkActive(_ context.Context, input MarkRecordingActiveInput) (Recording, error) {
	r.markActiveCalls++
	*r.order = append(*r.order, "mark-active")
	recording := r.records[input.RecordingID]
	recording.Status = RecordingStatusActive
	recording.EgressID = stringPointer(input.EgressID)
	r.records[input.RecordingID] = recording
	return recording, nil
}

func (r *fakeRecordingRepository) MarkFailed(_ context.Context, input MarkRecordingFailedInput) error {
	r.markFailedCalls++
	*r.order = append(*r.order, "mark-failed")
	recording := r.records[input.RecordingID]
	recording.Status = RecordingStatusFailed
	recording.EndedAt = &input.EndedAt
	r.records[input.RecordingID] = recording
	return nil
}

func (r *fakeRecordingRepository) Complete(_ context.Context, input CompleteRecordingInput) (Recording, error) {
	recording := r.records[input.RecordingID]
	recording.Status = RecordingStatusCompleted
	recording.EndedAt = &input.EndedAt
	recording.DurationSeconds = &input.DurationSeconds
	r.records[input.RecordingID] = recording
	return recording, nil
}

func (r *fakeRecordingRepository) GetVisibleRecording(_ context.Context, workspaceID, recordingID, _ uuid.UUID) (Recording, error) {
	r.getCalls++
	recording, ok := r.records[recordingID]
	if !ok || recording.WorkspaceID != workspaceID {
		return Recording{}, ErrRecordingNotFound
	}
	return recording, nil
}

func (r *fakeRecordingRepository) ListVisibleRecordings(_ context.Context, workspaceID, callID, _ uuid.UUID) ([]Recording, error) {
	r.listCalls++
	recordings := make([]Recording, 0, len(r.records))
	for _, recording := range r.records {
		if recording.WorkspaceID == workspaceID && recording.CallSessionID == callID {
			recordings = append(recordings, recording)
		}
	}
	return recordings, nil
}
