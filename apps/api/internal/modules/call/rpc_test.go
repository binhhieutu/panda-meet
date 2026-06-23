package call

import (
	"context"
	"errors"
	"strings"
	"testing"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/google/uuid"
)

func TestNewRPCHandlerRejectsMissingDependencies(t *testing.T) {
	var typedNil *fakeCallService
	cases := []struct {
		name       string
		service    callService
		tokenMaker *platformauth.TokenMaker
	}{
		{name: "nil service", tokenMaker: testCallTokenMaker(t)},
		{name: "typed nil service", service: typedNil, tokenMaker: testCallTokenMaker(t)},
		{name: "nil token maker", service: &fakeCallService{}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := NewRPCHandler(tt.service, tt.tokenMaker); err == nil {
				t.Fatal("NewRPCHandler() error = nil, want error")
			}
		})
	}
}

func TestRPCMissingBearerReturnsUnauthenticatedWithoutServiceCall(t *testing.T) {
	service := &fakeCallService{}
	client := newCallRPCClient(t, service, testCallTokenMaker(t))

	_, err := client.StartDirectCall(context.Background(), connect.NewRequest(&meetv1.StartDirectCallRequest{
		PeerUserId: uuid.NewString(),
	}))
	assertCallRPCCode(t, err, connect.CodeUnauthenticated, "StartDirectCall()")
	if service.calls != 0 {
		t.Fatalf("service calls = %d, want 0", service.calls)
	}
}

func TestRPCStartDirectCallRejectsInvalidPeerIDWithoutServiceCall(t *testing.T) {
	tokenMaker := testCallTokenMaker(t)
	token := issueCallAccessToken(t, tokenMaker, uuid.New(), uuid.New())
	service := &fakeCallService{}
	client := newCallRPCClient(t, service, tokenMaker)

	_, err := client.StartDirectCall(context.Background(), withCallBearer(connect.NewRequest(&meetv1.StartDirectCallRequest{
		PeerUserId: "not-a-uuid",
	}), token))
	assertCallRPCCode(t, err, connect.CodeInvalidArgument, "StartDirectCall()")
	if service.calls != 0 {
		t.Fatalf("service calls = %d, want 0", service.calls)
	}
}

func TestRPCMapsCallServiceDomainErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code connect.Code
	}{
		{name: "not found", err: ErrCallNotFound, code: connect.CodeNotFound},
		{name: "forbidden", err: ErrForbidden, code: connect.CodePermissionDenied},
		{name: "invalid argument", err: ErrInvalidArgument, code: connect.CodeInvalidArgument},
		{name: "call ended", err: ErrCallEnded, code: connect.CodeInvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenMaker := testCallTokenMaker(t)
			token := issueCallAccessToken(t, tokenMaker, uuid.New(), uuid.New())
			service := &fakeCallService{err: tt.err}
			client := newCallRPCClient(t, service, tokenMaker)

			_, err := client.JoinCall(context.Background(), withCallBearer(connect.NewRequest(&meetv1.JoinCallRequest{
				CallSessionId: uuid.NewString(),
			}), token))
			assertCallRPCCode(t, err, tt.code, "JoinCall()")
		})
	}
}

func TestRPCRedactsUnexpectedCallServiceErrors(t *testing.T) {
	tokenMaker := testCallTokenMaker(t)
	token := issueCallAccessToken(t, tokenMaker, uuid.New(), uuid.New())
	service := &fakeCallService{err: errors.New("database password leaked")}
	client := newCallRPCClient(t, service, tokenMaker)

	_, err := client.StartGroupCall(context.Background(), withCallBearer(connect.NewRequest(&meetv1.StartGroupCallRequest{
		RoomId: uuid.NewString(),
	}), token))
	assertCallRPCCode(t, err, connect.CodeInternal, "StartGroupCall()")
	if strings.Contains(err.Error(), "database password leaked") {
		t.Fatalf("StartGroupCall() error = %q, want redacted internal error", err.Error())
	}
}
