package entity

import "time"

// IssueStatus defines the workflow status of an issue.
type IssueStatus string

const (
	IssueStatusBacklog   IssueStatus = "backlog"
	IssueStatusTodo      IssueStatus = "todo"
	IssueStatusInProgress IssueStatus = "in_progress"
	IssueStatusInReview  IssueStatus = "in_review"
	IssueStatusDone      IssueStatus = "done"
	IssueStatusCancelled IssueStatus = "cancelled"
)

// IssuePriority defines the priority level of an issue.
type IssuePriority int

const (
	PriorityNoPriority IssuePriority = 0
	PriorityUrgent     IssuePriority = 1
	PriorityHigh       IssuePriority = 2
	PriorityMedium     IssuePriority = 3
	PriorityLow        IssuePriority = 4
)

// Issue represents a task/ticket in the system.
type Issue struct {
	ID             string        `json:"id" db:"id"`
	TeamID         string        `json:"team_id" db:"team_id"`
	ProjectID      *string       `json:"project_id" db:"project_id"`
	MilestoneID    *string       `json:"milestone_id" db:"milestone_id"`
	ParentID       *string       `json:"parent_id" db:"parent_id"`
	Identifier     string        `json:"identifier" db:"identifier"`
	SequenceNumber int           `json:"sequence_number" db:"sequence_number"`
	Title          string        `json:"title" db:"title"`
	Description    string        `json:"description" db:"description"`
	Status         IssueStatus   `json:"status" db:"status"`
	Priority       IssuePriority `json:"priority" db:"priority"`
	AssigneeID     *string       `json:"assignee_id" db:"assignee_id"`
	CreatorID      string        `json:"creator_id" db:"creator_id"`
	Estimate       *int          `json:"estimate" db:"estimate"`
	DueDate        *time.Time    `json:"due_date" db:"due_date"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at" db:"updated_at"`
}

// IssueLabel represents the many-to-many between issues and labels.
type IssueLabel struct {
	IssueID string `json:"issue_id" db:"issue_id"`
	LabelID string `json:"label_id" db:"label_id"`
}

// IssueRelationType defines the type of relationship between issues.
type IssueRelationType string

const (
	RelationBlocks      IssueRelationType = "blocks"
	RelationBlockedBy   IssueRelationType = "blocked_by"
	RelationDuplicate   IssueRelationType = "duplicate"
	RelationDuplicateOf IssueRelationType = "duplicate_of"
	RelationRelatesTo   IssueRelationType = "relates_to"
)

// IssueRelation represents a relationship between two issues.
type IssueRelation struct {
	ID             string            `json:"id" db:"id"`
	IssueID        string            `json:"issue_id" db:"issue_id"`
	RelatedIssueID string            `json:"related_issue_id" db:"related_issue_id"`
	Type           IssueRelationType `json:"type" db:"type"`
}
