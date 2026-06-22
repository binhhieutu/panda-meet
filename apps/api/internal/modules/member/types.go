// Package member contains workspace-scoped member listing use cases.
package member

import "github.com/google/uuid"

// PresenceOffline is the default member presence until realtime presence lands.
const PresenceOffline = "offline"

// Member is the safe workspace user projection exposed by member APIs.
type Member struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	Email       string
	DisplayName string
	Role        string
	Active      bool
	Presence    string
}
