package entity

import "time"

// Workspace represents a company/team workspace.
type Workspace struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Slug      string    `json:"slug" db:"slug"`
	LogoURL   string    `json:"logo_url" db:"logo_url"`
	CreatedBy string    `json:"created_by" db:"created_by"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// WorkspaceMemberRole defines roles within a workspace.
type WorkspaceMemberRole string

const (
	WorkspaceRoleOwner  WorkspaceMemberRole = "owner"
	WorkspaceRoleAdmin  WorkspaceMemberRole = "admin"
	WorkspaceRoleMember WorkspaceMemberRole = "member"
)

// WorkspaceMember represents membership of a user in a workspace.
type WorkspaceMember struct {
	WorkspaceID string              `json:"workspace_id" db:"workspace_id"`
	UserID      string              `json:"user_id" db:"user_id"`
	Role        WorkspaceMemberRole `json:"role" db:"role"`
	CreatedAt   time.Time           `json:"created_at" db:"created_at"`
}
