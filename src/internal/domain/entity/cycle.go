package entity

import "time"

// CycleStatus defines the status of a cycle (sprint).
type CycleStatus string

const (
	CycleStatusDraft     CycleStatus = "draft"
	CycleStatusActive    CycleStatus = "active"
	CycleStatusCompleted CycleStatus = "completed"
)

// Cycle represents a sprint/iteration within a team.
type Cycle struct {
	ID          string      `json:"id" db:"id"`
	TeamID      string      `json:"team_id" db:"team_id"`
	Number      int         `json:"number" db:"number"`
	Name        string      `json:"name" db:"name"`
	Description string      `json:"description" db:"description"`
	StartDate   time.Time   `json:"start_date" db:"start_date"`
	EndDate     time.Time   `json:"end_date" db:"end_date"`
	Status      CycleStatus `json:"status" db:"status"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`
}

// CycleIssue represents an issue being part of a cycle.
type CycleIssue struct {
	CycleID   string    `json:"cycle_id" db:"cycle_id"`
	IssueID   string    `json:"issue_id" db:"issue_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
