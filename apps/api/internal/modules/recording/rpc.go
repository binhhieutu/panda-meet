package recording

import (
	"context"
	"errors"
	"net/http"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/rpcauth"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type recordingService interface {
	StartRecording(ctx context.Context, workspaceID, callID, userID uuid.UUID) (Recording, error)
	StopRecording(ctx context.Context, workspaceID, recordingID, userID uuid.UUID) (Recording, error)
	ListRecordings(ctx context.Context, workspaceID, callID, userID uuid.UUID) ([]Recording, error)
	GetRecordingPlaybackURL(ctx context.Context, workspaceID, recordingID, userID uuid.UUID) (string, error)
}

type rpcHandler struct {
	service    recordingService
	tokenMaker *platformauth.TokenMaker
}

// NewRPCHandler builds the ConnectRPC RecordingService handler and route pattern.
func NewRPCHandler(service recordingService, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	if isNilDependency(service) {
		return "", nil, errors.New("recording rpc service is nil")
	}
	if tokenMaker == nil {
		return "", nil, errors.New("recording rpc token maker is nil")
	}
	path, handler := meetv1connect.NewRecordingServiceHandler(&rpcHandler{
		service:    service,
		tokenMaker: tokenMaker,
	})
	return path, handler, nil
}

func (h *rpcHandler) StartRecording(ctx context.Context, req *connect.Request[meetv1.StartRecordingRequest]) (*connect.Response[meetv1.StartRecordingResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	callID, err := parseRecordingUUID(req.Msg.GetCallSessionId())
	if err != nil {
		return nil, err
	}
	recording, err := h.service.StartRecording(ctx, claims.WorkspaceID, callID, claims.UserID)
	if err != nil {
		return nil, recordingRPCError(err)
	}
	return connect.NewResponse(&meetv1.StartRecordingResponse{Recording: newRPCRecording(recording)}), nil
}

func (h *rpcHandler) StopRecording(ctx context.Context, req *connect.Request[meetv1.StopRecordingRequest]) (*connect.Response[meetv1.StopRecordingResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	recordingID, err := parseRecordingUUID(req.Msg.GetRecordingId())
	if err != nil {
		return nil, err
	}
	recording, err := h.service.StopRecording(ctx, claims.WorkspaceID, recordingID, claims.UserID)
	if err != nil {
		return nil, recordingRPCError(err)
	}
	return connect.NewResponse(&meetv1.StopRecordingResponse{Recording: newRPCRecording(recording)}), nil
}

func (h *rpcHandler) ListRecordings(ctx context.Context, req *connect.Request[meetv1.ListRecordingsRequest]) (*connect.Response[meetv1.ListRecordingsResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	callID, err := parseRecordingUUID(req.Msg.GetCallSessionId())
	if err != nil {
		return nil, err
	}
	recordings, err := h.service.ListRecordings(ctx, claims.WorkspaceID, callID, claims.UserID)
	if err != nil {
		return nil, recordingRPCError(err)
	}
	return connect.NewResponse(&meetv1.ListRecordingsResponse{Recordings: newRPCRecordings(recordings)}), nil
}

func (h *rpcHandler) GetRecordingPlaybackUrl(ctx context.Context, req *connect.Request[meetv1.GetRecordingPlaybackUrlRequest]) (*connect.Response[meetv1.GetRecordingPlaybackUrlResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	recordingID, err := parseRecordingUUID(req.Msg.GetRecordingId())
	if err != nil {
		return nil, err
	}
	url, err := h.service.GetRecordingPlaybackURL(ctx, claims.WorkspaceID, recordingID, claims.UserID)
	if err != nil {
		return nil, recordingRPCError(err)
	}
	return connect.NewResponse(&meetv1.GetRecordingPlaybackUrlResponse{Url: url}), nil
}

func parseRecordingUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	}
	return id, nil
}

func recordingRPCError(err error) error {
	switch {
	case errors.Is(err, ErrRecordingNotFound), errors.Is(err, ErrCallNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, ErrForbidden):
		return connect.NewError(connect.CodePermissionDenied, ErrForbidden)
	case errors.Is(err, ErrInvalidArgument), errors.Is(err, ErrCallEnded),
		errors.Is(err, ErrPlaybackNotReady), errors.Is(err, ErrRecordingNotActive):
		return connect.NewError(connect.CodeInvalidArgument, ErrInvalidArgument)
	default:
		return connect.NewError(connect.CodeInternal, errors.New("internal error"))
	}
}

func newRPCRecordings(recordings []Recording) []*meetv1.Recording {
	out := make([]*meetv1.Recording, 0, len(recordings))
	for _, recording := range recordings {
		out = append(out, newRPCRecording(recording))
	}
	return out
}

func newRPCRecording(recording Recording) *meetv1.Recording {
	var endedAt *timestamppb.Timestamp
	if recording.EndedAt != nil {
		endedAt = timestamppb.New(*recording.EndedAt)
	}
	return &meetv1.Recording{
		Id:              recording.ID.String(),
		WorkspaceId:     recording.WorkspaceID.String(),
		CallSessionId:   recording.CallSessionID.String(),
		EgressId:        optionalString(recording.EgressID),
		Status:          newRPCRecordingStatus(recording.Status),
		ObjectKey:       optionalString(recording.ObjectKey),
		StartedBy:       recording.StartedBy.String(),
		StartedAt:       timestamppb.New(recording.StartedAt),
		EndedAt:         endedAt,
		DurationSeconds: optionalDuration(recording.DurationSeconds),
	}
}

func newRPCRecordingStatus(status string) meetv1.RecordingStatus {
	switch status {
	case RecordingStatusStarting:
		return meetv1.RecordingStatus_RECORDING_STATUS_STARTING
	case RecordingStatusActive:
		return meetv1.RecordingStatus_RECORDING_STATUS_ACTIVE
	case RecordingStatusCompleted:
		return meetv1.RecordingStatus_RECORDING_STATUS_COMPLETED
	case RecordingStatusFailed:
		return meetv1.RecordingStatus_RECORDING_STATUS_FAILED
	default:
		return meetv1.RecordingStatus_RECORDING_STATUS_UNSPECIFIED
	}
}

func optionalDuration(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}
