package entity

import "time"

// MilestoneStatus defines the status of a milestone.
type MilestoneStatus string

const (
	MilestoneStatusBacklog   MilestoneStatus = "backlog"
	MilestoneStatusStarted   MilestoneStatus = "started"
	MilestoneStatusCompleted MilestoneStatus = "completed"
)

// Milestone represents a milestone within a project.
type Milestone struct {
	ID          string          `json:"id" db:"id"`
	ProjectID   string          `json:"project_id" db:"project_id"`
	Name        string          `json:"name" db:"name"`
	Description string          `json:"description" db:"description"`
	DueDate     *time.Time      `json:"due_date" db:"due_date"`
	Status      MilestoneStatus `json:"status" db:"status"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}
