package port

import (
	"context"

	"github.com/gothi/linear/src/internal/domain/entity"
)

// --- Auth ---

type RegisterInput struct {
	Email    string `json:"email" validate:"required,email"`
	Name     string `json:"name" validate:"required,min=2"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AuthOutput struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         *entity.User `json:"user"`
}

type RefreshInput struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type ForgotPasswordInput struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordInput struct {
	Token    string `json:"token" validate:"required"`
	Password string `json:"password" validate:"required,min=8"`
}

type AuthService interface {
	Register(ctx context.Context, input RegisterInput) (*AuthOutput, error)
	Login(ctx context.Context, input LoginInput) (*AuthOutput, error)
	Refresh(ctx context.Context, input RefreshInput) (*AuthOutput, error)
	Logout(ctx context.Context, userID, tokenID string) error
	ForgotPassword(ctx context.Context, input ForgotPasswordInput) error
	ResetPassword(ctx context.Context, input ResetPasswordInput) error
}

// --- Workspace ---

type CreateWorkspaceInput struct {
	Name    string `json:"name" validate:"required,min=2"`
	Slug    string `json:"slug" validate:"required,min=2,max=50,alphanum"`
	LogoURL string `json:"logo_url"`
}

type UpdateWorkspaceInput struct {
	Name    string `json:"name"`
	LogoURL string `json:"logo_url"`
}

type WorkspaceService interface {
	Create(ctx context.Context, userID string, input CreateWorkspaceInput) (*entity.Workspace, error)
	GetByID(ctx context.Context, id string) (*entity.Workspace, error)
	ListByUser(ctx context.Context, userID string) ([]*entity.Workspace, error)
	Update(ctx context.Context, id string, input UpdateWorkspaceInput) (*entity.Workspace, error)
	Delete(ctx context.Context, id, userID string) error
	ListMembers(ctx context.Context, workspaceID string) ([]*entity.WorkspaceMember, error)
	RemoveMember(ctx context.Context, workspaceID, actorID, targetUserID string) error
	UpdateMemberRole(ctx context.Context, workspaceID, actorID, targetUserID string, role entity.WorkspaceMemberRole) error
}

// --- Team ---

type CreateTeamInput struct {
	Name        string `json:"name" validate:"required,min=2"`
	Identifier  string `json:"identifier" validate:"required,min=2,max=6,uppercase"`
	Description string `json:"description"`
}

type UpdateTeamInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type TeamService interface {
	Create(ctx context.Context, workspaceID, userID string, input CreateTeamInput) (*entity.Team, error)
	GetByID(ctx context.Context, id string) (*entity.Team, error)
	ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Team, error)
	Update(ctx context.Context, id string, input UpdateTeamInput) (*entity.Team, error)
	Delete(ctx context.Context, id string) error
	AddMember(ctx context.Context, teamID, userID string, role entity.TeamMemberRole) error
	ListMembers(ctx context.Context, teamID string) ([]*entity.TeamMember, error)
	RemoveMember(ctx context.Context, teamID, userID string) error
}

// --- Project ---

type CreateProjectInput struct {
	Name        string                `json:"name" validate:"required,min=2"`
	Description string                `json:"description"`
	Status      entity.ProjectStatus  `json:"status"`
	TeamID      *string               `json:"team_id"`
	LeadID      *string               `json:"lead_id"`
	TargetDate  *string               `json:"target_date"`
}

type UpdateProjectInput struct {
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Status      entity.ProjectStatus  `json:"status"`
	LeadID      *string               `json:"lead_id"`
	TargetDate  *string               `json:"target_date"`
}

type ProjectService interface {
	Create(ctx context.Context, workspaceID string, input CreateProjectInput) (*entity.Project, error)
	GetByID(ctx context.Context, id string) (*entity.Project, error)
	ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Project, error)
	Update(ctx context.Context, id string, input UpdateProjectInput) (*entity.Project, error)
	Delete(ctx context.Context, id string) error
	AddMember(ctx context.Context, projectID, userID string) error
	ListMembers(ctx context.Context, projectID string) ([]*entity.ProjectMember, error)
	RemoveMember(ctx context.Context, projectID, userID string) error
}

// --- Cycle ---

type CreateCycleInput struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	StartDate   string `json:"start_date" validate:"required"`
	EndDate     string `json:"end_date" validate:"required"`
}

type UpdateCycleInput struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	StartDate   string              `json:"start_date"`
	EndDate     string              `json:"end_date"`
	Status      entity.CycleStatus  `json:"status"`
}

type CycleService interface {
	Create(ctx context.Context, teamID string, input CreateCycleInput) (*entity.Cycle, error)
	GetByID(ctx context.Context, id string) (*entity.Cycle, error)
	ListByTeam(ctx context.Context, teamID string) ([]*entity.Cycle, error)
	Update(ctx context.Context, id string, input UpdateCycleInput) (*entity.Cycle, error)
	Delete(ctx context.Context, id string) error
	AddIssue(ctx context.Context, cycleID, issueID string) error
	RemoveIssue(ctx context.Context, cycleID, issueID string) error
}

// --- Milestone ---

type CreateMilestoneInput struct {
	Name        string                  `json:"name" validate:"required"`
	Description string                  `json:"description"`
	DueDate     *string                 `json:"due_date"`
	Status      entity.MilestoneStatus  `json:"status"`
}

type UpdateMilestoneInput struct {
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	DueDate     *string                 `json:"due_date"`
	Status      entity.MilestoneStatus  `json:"status"`
}

type MilestoneService interface {
	Create(ctx context.Context, projectID string, input CreateMilestoneInput) (*entity.Milestone, error)
	GetByID(ctx context.Context, id string) (*entity.Milestone, error)
	ListByProject(ctx context.Context, projectID string) ([]*entity.Milestone, error)
	Update(ctx context.Context, id string, input UpdateMilestoneInput) (*entity.Milestone, error)
	Delete(ctx context.Context, id string) error
}

// --- Label ---

type CreateLabelInput struct {
	Name  string `json:"name" validate:"required"`
	Color string `json:"color" validate:"required"`
}

type UpdateLabelInput struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type LabelService interface {
	Create(ctx context.Context, workspaceID string, input CreateLabelInput) (*entity.Label, error)
	GetByID(ctx context.Context, id string) (*entity.Label, error)
	ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Label, error)
	Update(ctx context.Context, id string, input UpdateLabelInput) (*entity.Label, error)
	Delete(ctx context.Context, id string) error
}

// --- Issue ---

type CreateIssueInput struct {
	Title       string                `json:"title" validate:"required,min=1"`
	Description string                `json:"description"`
	Status      entity.IssueStatus    `json:"status"`
	Priority    entity.IssuePriority  `json:"priority"`
	AssigneeID  *string               `json:"assignee_id"`
	ProjectID   *string               `json:"project_id"`
	MilestoneID *string               `json:"milestone_id"`
	ParentID    *string               `json:"parent_id"`
	Estimate    *int                  `json:"estimate"`
	DueDate     *string               `json:"due_date"`
	LabelIDs    []string              `json:"label_ids"`
}

type UpdateIssueInput struct {
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Status      entity.IssueStatus    `json:"status"`
	Priority    entity.IssuePriority  `json:"priority"`
	AssigneeID  *string               `json:"assignee_id"`
	ProjectID   *string               `json:"project_id"`
	MilestoneID *string               `json:"milestone_id"`
	Estimate    *int                  `json:"estimate"`
	DueDate     *string               `json:"due_date"`
}

type IssueService interface {
	Create(ctx context.Context, teamID, creatorID string, input CreateIssueInput) (*entity.Issue, error)
	GetByID(ctx context.Context, id string) (*entity.Issue, error)
	ListByTeam(ctx context.Context, teamID string, filter IssueFilter) ([]*entity.Issue, int, error)
	Update(ctx context.Context, id, actorID string, input UpdateIssueInput) (*entity.Issue, error)
	Delete(ctx context.Context, id string) error
	Assign(ctx context.Context, issueID, assigneeID, actorID string) error
	AddLabel(ctx context.Context, issueID, labelID string) error
	RemoveLabel(ctx context.Context, issueID, labelID string) error
	AddRelation(ctx context.Context, issueID, relatedIssueID string, relType entity.IssueRelationType) (*entity.IssueRelation, error)
	ListSubIssues(ctx context.Context, parentID string) ([]*entity.Issue, error)
}

// --- Comment ---

type CreateCommentInput struct {
	Body     string  `json:"body" validate:"required,min=1"`
	ParentID *string `json:"parent_id"`
}

type UpdateCommentInput struct {
	Body string `json:"body" validate:"required,min=1"`
}

type CommentService interface {
	Create(ctx context.Context, issueID, userID string, input CreateCommentInput) (*entity.Comment, error)
	GetByID(ctx context.Context, id string) (*entity.Comment, error)
	ListByIssue(ctx context.Context, issueID string) ([]*entity.Comment, error)
	Update(ctx context.Context, id, userID string, input UpdateCommentInput) (*entity.Comment, error)
	Delete(ctx context.Context, id, userID string) error
}

// --- Notification ---

type NotificationService interface {
	ListForUser(ctx context.Context, userID string, onlyUnread bool) ([]*entity.Notification, error)
	MarkRead(ctx context.Context, id, userID string) error
	MarkAllRead(ctx context.Context, userID string) error
	Create(ctx context.Context, n *entity.Notification) error
}

// --- Invite ---

type CreateInviteInput struct {
	Email string                    `json:"email" validate:"required,email"`
	Role  entity.WorkspaceMemberRole `json:"role" validate:"required"`
}

type InviteService interface {
	Create(ctx context.Context, workspaceID, inviterID string, input CreateInviteInput) (*entity.Invite, error)
	GetByToken(ctx context.Context, token string) (*entity.Invite, error)
	Accept(ctx context.Context, token, userID string) error
}

// --- User ---

type UpdateUserInput struct {
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

type UserService interface {
	GetByID(ctx context.Context, id string) (*entity.User, error)
	UpdateMe(ctx context.Context, id string, input UpdateUserInput) (*entity.User, error)
}
