package entity

import "time"

// Team represents a team within a workspace.
type Team struct {
	ID          string    `json:"id" db:"id"`
	WorkspaceID string    `json:"workspace_id" db:"workspace_id"`
	Name        string    `json:"name" db:"name"`
	Identifier  string    `json:"identifier" db:"identifier"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// TeamMemberRole defines roles within a team.
type TeamMemberRole string

const (
	TeamRoleAdmin  TeamMemberRole = "admin"
	TeamRoleMember TeamMemberRole = "member"
)

// TeamMember represents membership of a user in a team.
type TeamMember struct {
	TeamID    string         `json:"team_id" db:"team_id"`
	UserID    string         `json:"user_id" db:"user_id"`
	Role      TeamMemberRole `json:"role" db:"role"`
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
}
