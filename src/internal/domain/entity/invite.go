package entity

import "time"

// Invite represents a workspace invitation.
type Invite struct {
	ID          string              `json:"id" db:"id"`
	WorkspaceID string              `json:"workspace_id" db:"workspace_id"`
	Email       string              `json:"email" db:"email"`
	Role        WorkspaceMemberRole `json:"role" db:"role"`
	Token       string              `json:"token" db:"token"`
	InvitedBy   string              `json:"invited_by" db:"invited_by"`
	AcceptedAt  *time.Time          `json:"accepted_at" db:"accepted_at"`
	ExpiresAt   time.Time           `json:"expires_at" db:"expires_at"`
	CreatedAt   time.Time           `json:"created_at" db:"created_at"`
}
