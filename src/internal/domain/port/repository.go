package port

import (
	"context"

	"github.com/gothi/linear/src/internal/domain/entity"
)

// UserRepository defines data access for users.
type UserRepository interface {
	Create(ctx context.Context, u *entity.User) error
	GetByID(ctx context.Context, id string) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, u *entity.User) error
}

// WorkspaceRepository defines data access for workspaces.
type WorkspaceRepository interface {
	Create(ctx context.Context, w *entity.Workspace) error
	GetByID(ctx context.Context, id string) (*entity.Workspace, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Workspace, error)
	ListByUserID(ctx context.Context, userID string) ([]*entity.Workspace, error)
	Update(ctx context.Context, w *entity.Workspace) error
	Delete(ctx context.Context, id string) error
}

// WorkspaceMemberRepository defines data access for workspace members.
type WorkspaceMemberRepository interface {
	Add(ctx context.Context, m *entity.WorkspaceMember) error
	Get(ctx context.Context, workspaceID, userID string) (*entity.WorkspaceMember, error)
	List(ctx context.Context, workspaceID string) ([]*entity.WorkspaceMember, error)
	UpdateRole(ctx context.Context, workspaceID, userID string, role entity.WorkspaceMemberRole) error
	Remove(ctx context.Context, workspaceID, userID string) error
}

// TeamRepository defines data access for teams.
type TeamRepository interface {
	Create(ctx context.Context, t *entity.Team) error
	GetByID(ctx context.Context, id string) (*entity.Team, error)
	GetByIdentifier(ctx context.Context, workspaceID, identifier string) (*entity.Team, error)
	ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Team, error)
	Update(ctx context.Context, t *entity.Team) error
	Delete(ctx context.Context, id string) error
}

// TeamMemberRepository defines data access for team members.
type TeamMemberRepository interface {
	Add(ctx context.Context, m *entity.TeamMember) error
	Get(ctx context.Context, teamID, userID string) (*entity.TeamMember, error)
	List(ctx context.Context, teamID string) ([]*entity.TeamMember, error)
	Remove(ctx context.Context, teamID, userID string) error
}

// ProjectRepository defines data access for projects.
type ProjectRepository interface {
	Create(ctx context.Context, p *entity.Project) error
	GetByID(ctx context.Context, id string) (*entity.Project, error)
	ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Project, error)
	Update(ctx context.Context, p *entity.Project) error
	Delete(ctx context.Context, id string) error
}

// ProjectMemberRepository defines data access for project members.
type ProjectMemberRepository interface {
	Add(ctx context.Context, m *entity.ProjectMember) error
	List(ctx context.Context, projectID string) ([]*entity.ProjectMember, error)
	Remove(ctx context.Context, projectID, userID string) error
}

// CycleRepository defines data access for cycles.
type CycleRepository interface {
	Create(ctx context.Context, c *entity.Cycle) error
	GetByID(ctx context.Context, id string) (*entity.Cycle, error)
	ListByTeam(ctx context.Context, teamID string) ([]*entity.Cycle, error)
	ListActiveByTeam(ctx context.Context, teamID string) ([]*entity.Cycle, error)
	Update(ctx context.Context, c *entity.Cycle) error
	Delete(ctx context.Context, id string) error
	HasOverlap(ctx context.Context, teamID string, start, end interface{}, excludeID string) (bool, error)
	NextNumber(ctx context.Context, teamID string) (int, error)
}

// CycleIssueRepository defines data access for cycle-issue associations.
type CycleIssueRepository interface {
	Add(ctx context.Context, ci *entity.CycleIssue) error
	Remove(ctx context.Context, cycleID, issueID string) error
	ListByCycle(ctx context.Context, cycleID string) ([]*entity.CycleIssue, error)
	ListActiveCyclesForIssue(ctx context.Context, issueID string) ([]*entity.CycleIssue, error)
}

// MilestoneRepository defines data access for milestones.
type MilestoneRepository interface {
	Create(ctx context.Context, m *entity.Milestone) error
	GetByID(ctx context.Context, id string) (*entity.Milestone, error)
	ListByProject(ctx context.Context, projectID string) ([]*entity.Milestone, error)
	Update(ctx context.Context, m *entity.Milestone) error
	Delete(ctx context.Context, id string) error
}

// LabelRepository defines data access for labels.
type LabelRepository interface {
	Create(ctx context.Context, l *entity.Label) error
	GetByID(ctx context.Context, id string) (*entity.Label, error)
	ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Label, error)
	Update(ctx context.Context, l *entity.Label) error
	Delete(ctx context.Context, id string) error
}

// IssueFilter holds optional filters for listing issues.
type IssueFilter struct {
	Status   string
	Priority *int
	Assignee string
	Project  string
	Cycle    string
	Label    string
	Page     int
	Limit    int
}

// IssueRepository defines data access for issues.
type IssueRepository interface {
	Create(ctx context.Context, i *entity.Issue) error
	GetByID(ctx context.Context, id string) (*entity.Issue, error)
	ListByTeam(ctx context.Context, teamID string, filter IssueFilter) ([]*entity.Issue, int, error)
	ListSubIssues(ctx context.Context, parentID string) ([]*entity.Issue, error)
	Update(ctx context.Context, i *entity.Issue) error
	Delete(ctx context.Context, id string) error
}

// IssueLabelRepository defines data access for issue-label associations.
type IssueLabelRepository interface {
	Add(ctx context.Context, il *entity.IssueLabel) error
	Remove(ctx context.Context, issueID, labelID string) error
	ListByIssue(ctx context.Context, issueID string) ([]*entity.IssueLabel, error)
}

// IssueRelationRepository defines data access for issue relations.
type IssueRelationRepository interface {
	Create(ctx context.Context, r *entity.IssueRelation) error
	ListByIssue(ctx context.Context, issueID string) ([]*entity.IssueRelation, error)
	Delete(ctx context.Context, id string) error
}

// CommentRepository defines data access for comments.
type CommentRepository interface {
	Create(ctx context.Context, c *entity.Comment) error
	GetByID(ctx context.Context, id string) (*entity.Comment, error)
	ListByIssue(ctx context.Context, issueID string) ([]*entity.Comment, error)
	Update(ctx context.Context, c *entity.Comment) error
	Delete(ctx context.Context, id string) error
}

// NotificationRepository defines data access for notifications.
type NotificationRepository interface {
	Create(ctx context.Context, n *entity.Notification) error
	GetByID(ctx context.Context, id string) (*entity.Notification, error)
	ListByUser(ctx context.Context, userID string, onlyUnread bool) ([]*entity.Notification, error)
	MarkRead(ctx context.Context, id string) error
	MarkAllRead(ctx context.Context, userID string) error
}

// InviteRepository defines data access for invites.
type InviteRepository interface {
	Create(ctx context.Context, i *entity.Invite) error
	GetByToken(ctx context.Context, token string) (*entity.Invite, error)
	GetByID(ctx context.Context, id string) (*entity.Invite, error)
	ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Invite, error)
	Accept(ctx context.Context, token string) error
}
