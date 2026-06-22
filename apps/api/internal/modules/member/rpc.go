package member

import (
	"context"
	"errors"
	"net/http"
	"reflect"

	"connectrpc.com/connect"
	meetv1 "github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1"
	"github.com/binhhieutu/panda-meet/apps/api/gen/panda/meet/v1/meetv1connect"
	platformauth "github.com/binhhieutu/panda-meet/apps/api/internal/platform/auth"
	"github.com/binhhieutu/panda-meet/apps/api/internal/platform/rpcauth"
	"github.com/google/uuid"
)

type memberService interface {
	ListMembers(ctx context.Context, workspaceID uuid.UUID) ([]Member, error)
}

type rpcHandler struct {
	service    memberService
	tokenMaker *platformauth.TokenMaker
}

// NewRPCHandler builds the ConnectRPC MemberService handler and route pattern.
func NewRPCHandler(service memberService, tokenMaker *platformauth.TokenMaker) (string, http.Handler, error) {
	if isNilMemberService(service) {
		return "", nil, errors.New("member rpc service is nil")
	}
	if tokenMaker == nil {
		return "", nil, errors.New("member rpc token maker is nil")
	}
	path, handler := meetv1connect.NewMemberServiceHandler(&rpcHandler{
		service:    service,
		tokenMaker: tokenMaker,
	})
	return path, handler, nil
}

func (h *rpcHandler) ListMembers(ctx context.Context, req *connect.Request[meetv1.ListMembersRequest]) (*connect.Response[meetv1.ListMembersResponse], error) {
	claims, err := rpcauth.Authenticate(req.Header(), h.tokenMaker)
	if err != nil {
		return nil, err
	}
	members, err := h.service.ListMembers(ctx, claims.WorkspaceID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("internal error"))
	}
	return connect.NewResponse(&meetv1.ListMembersResponse{Members: newRPCMembers(members)}), nil
}

func newRPCMembers(members []Member) []*meetv1.Member {
	out := make([]*meetv1.Member, 0, len(members))
	for _, member := range members {
		out = append(out, newRPCMember(member))
	}
	return out
}

func newRPCMember(member Member) *meetv1.Member {
	return &meetv1.Member{
		User: &meetv1.User{
			Id:          member.ID.String(),
			WorkspaceId: member.WorkspaceID.String(),
			Email:       member.Email,
			DisplayName: member.DisplayName,
			Role:        member.Role,
			Active:      member.Active,
		},
		Presence: member.Presence,
	}
}

func isNilMemberService(service memberService) bool {
	if service == nil {
		return true
	}
	value := reflect.ValueOf(service)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
