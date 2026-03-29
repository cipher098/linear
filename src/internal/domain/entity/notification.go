package entity

import "time"

// NotificationType defines the type of notification.
type NotificationType string

const (
	NotificationIssueAssigned      NotificationType = "issue_assigned"
	NotificationCommentAdded       NotificationType = "comment_added"
	NotificationIssueStatusChanged NotificationType = "issue_status_changed"
	NotificationIssueMentioned     NotificationType = "issue_mentioned"
)

// Notification represents a notification for a user.
type Notification struct {
	ID        string           `json:"id" db:"id"`
	UserID    string           `json:"user_id" db:"user_id"`
	ActorID   string           `json:"actor_id" db:"actor_id"`
	Type      NotificationType `json:"type" db:"type"`
	IssueID   *string          `json:"issue_id" db:"issue_id"`
	CommentID *string          `json:"comment_id" db:"comment_id"`
	ReadAt    *time.Time       `json:"read_at" db:"read_at"`
	CreatedAt time.Time        `json:"created_at" db:"created_at"`
}
