package recording

import (
	"errors"
	"testing"
	"time"

	callpkg "github.com/binhhieutu/panda-meet/apps/api/internal/modules/call"
	platformstorage "github.com/binhhieutu/panda-meet/apps/api/internal/platform/storage"
	"github.com/google/uuid"
)

var (
	testWorkspaceID          = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testUserID               = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	testCallID               = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	testRecordingID          = uuid.MustParse("44444444-4444-4444-4444-444444444444")
	testStartedAt            = time.Date(2026, 6, 23, 10, 0, 0, 0, time.UTC)
	testEndedAt              = time.Date(2026, 6, 23, 11, 0, 0, 0, time.UTC)
	testEgressID             = "egress-123"
	testLiveKitRoom          = "room-alpha"
	testPlaybackURL          = "https://storage.panda.test/panda-recordings/recording.mp4"
	testObjectKey            = "recordings/11111111-1111-1111-1111-111111111111/33333333-3333-3333-3333-333333333333/44444444-4444-4444-4444-444444444444.mp4"
	testStorage              = platformstorage.Config{Endpoint: "http://minio:9000", PublicEndpoint: "http://127.0.0.1:9000", Region: "us-east-1", Bucket: "panda-recordings", AccessKey: "pandaadmin", SecretKey: "PandaMeet123!", ForcePathStyle: true, PresignTTL: 15 * time.Minute}
	errEgressUnavailable     = errors.New("egress unavailable")
	errRepositoryUnavailable = errors.New("repository unavailable")
	errSignerUnavailable     = errors.New("signer unavailable")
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
