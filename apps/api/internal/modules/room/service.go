package room

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

// Service coordinates workspace room use cases.
type Service struct {
	repository Repository
}

// NewService creates a room service backed by repository.
func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

// ListRooms returns rooms visible to a workspace member.
func (s *Service) ListRooms(ctx context.Context, workspaceID, userID uuid.UUID) ([]Room, error) {
	return s.repository.ListRooms(ctx, workspaceID, userID)
}

// GetRoom returns a room only when the caller is a member.
func (s *Service) GetRoom(ctx context.Context, workspaceID, roomID, userID uuid.UUID) (Room, error) {
	return s.repository.GetRoomForMember(ctx, workspaceID, roomID, userID)
}

// CreateDirectRoom creates or returns a direct room for caller and peer.
func (s *Service) CreateDirectRoom(ctx context.Context, workspaceID, userID, peerID uuid.UUID) (Room, error) {
	if userID == peerID {
		return Room{}, ErrInvalidArgument
	}
	return s.repository.EnsureDirectRoom(ctx, workspaceID, userID, peerID)
}

// CreateGroupRoom validates and creates a named group room.
func (s *Service) CreateGroupRoom(ctx context.Context, input CreateGroupRoomInput) (Room, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len(input.MemberUserIDs) == 0 {
		return Room{}, ErrInvalidArgument
	}
	input.Name = name
	input.MemberUserIDs = uniqueMembers(input.CreatorUserID, input.MemberUserIDs)
	return s.repository.CreateGroupRoom(ctx, input)
}

func uniqueMembers(callerID uuid.UUID, memberIDs []uuid.UUID) []uuid.UUID {
	seen := map[uuid.UUID]struct{}{callerID: {}}
	unique := []uuid.UUID{callerID}
	for _, memberID := range memberIDs {
		if _, ok := seen[memberID]; ok {
			continue
		}
		seen[memberID] = struct{}{}
		unique = append(unique, memberID)
	}
	return unique
}
