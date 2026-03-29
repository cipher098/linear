package testmock

import (
	"context"

	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository mocks port.UserRepository.
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, u *entity.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*entity.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, u *entity.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

// MockWorkspaceRepository mocks port.WorkspaceRepository.
type MockWorkspaceRepository struct {
	mock.Mock
}

func (m *MockWorkspaceRepository) Create(ctx context.Context, w *entity.Workspace) error {
	args := m.Called(ctx, w)
	return args.Error(0)
}

func (m *MockWorkspaceRepository) GetByID(ctx context.Context, id string) (*entity.Workspace, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Workspace), args.Error(1)
}

func (m *MockWorkspaceRepository) GetBySlug(ctx context.Context, slug string) (*entity.Workspace, error) {
	args := m.Called(ctx, slug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Workspace), args.Error(1)
}

func (m *MockWorkspaceRepository) ListByUserID(ctx context.Context, userID string) ([]*entity.Workspace, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Workspace), args.Error(1)
}

func (m *MockWorkspaceRepository) Update(ctx context.Context, w *entity.Workspace) error {
	args := m.Called(ctx, w)
	return args.Error(0)
}

func (m *MockWorkspaceRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockWorkspaceMemberRepository mocks port.WorkspaceMemberRepository.
type MockWorkspaceMemberRepository struct {
	mock.Mock
}

func (m *MockWorkspaceMemberRepository) Add(ctx context.Context, mem *entity.WorkspaceMember) error {
	args := m.Called(ctx, mem)
	return args.Error(0)
}

func (m *MockWorkspaceMemberRepository) Get(ctx context.Context, workspaceID, userID string) (*entity.WorkspaceMember, error) {
	args := m.Called(ctx, workspaceID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.WorkspaceMember), args.Error(1)
}

func (m *MockWorkspaceMemberRepository) List(ctx context.Context, workspaceID string) ([]*entity.WorkspaceMember, error) {
	args := m.Called(ctx, workspaceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.WorkspaceMember), args.Error(1)
}

func (m *MockWorkspaceMemberRepository) UpdateRole(ctx context.Context, workspaceID, userID string, role entity.WorkspaceMemberRole) error {
	args := m.Called(ctx, workspaceID, userID, role)
	return args.Error(0)
}

func (m *MockWorkspaceMemberRepository) Remove(ctx context.Context, workspaceID, userID string) error {
	args := m.Called(ctx, workspaceID, userID)
	return args.Error(0)
}

// MockTeamRepository mocks port.TeamRepository.
type MockTeamRepository struct {
	mock.Mock
}

func (m *MockTeamRepository) Create(ctx context.Context, t *entity.Team) error {
	args := m.Called(ctx, t)
	return args.Error(0)
}

func (m *MockTeamRepository) GetByID(ctx context.Context, id string) (*entity.Team, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Team), args.Error(1)
}

func (m *MockTeamRepository) GetByIdentifier(ctx context.Context, workspaceID, identifier string) (*entity.Team, error) {
	args := m.Called(ctx, workspaceID, identifier)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Team), args.Error(1)
}

func (m *MockTeamRepository) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Team, error) {
	args := m.Called(ctx, workspaceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Team), args.Error(1)
}

func (m *MockTeamRepository) Update(ctx context.Context, t *entity.Team) error {
	args := m.Called(ctx, t)
	return args.Error(0)
}

func (m *MockTeamRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockTeamMemberRepository mocks port.TeamMemberRepository.
type MockTeamMemberRepository struct {
	mock.Mock
}

func (m *MockTeamMemberRepository) Add(ctx context.Context, mem *entity.TeamMember) error {
	args := m.Called(ctx, mem)
	return args.Error(0)
}

func (m *MockTeamMemberRepository) Get(ctx context.Context, teamID, userID string) (*entity.TeamMember, error) {
	args := m.Called(ctx, teamID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.TeamMember), args.Error(1)
}

func (m *MockTeamMemberRepository) List(ctx context.Context, teamID string) ([]*entity.TeamMember, error) {
	args := m.Called(ctx, teamID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.TeamMember), args.Error(1)
}

func (m *MockTeamMemberRepository) Remove(ctx context.Context, teamID, userID string) error {
	args := m.Called(ctx, teamID, userID)
	return args.Error(0)
}

// MockIssueRepository mocks port.IssueRepository.
type MockIssueRepository struct {
	mock.Mock
}

func (m *MockIssueRepository) Create(ctx context.Context, i *entity.Issue) error {
	args := m.Called(ctx, i)
	return args.Error(0)
}

func (m *MockIssueRepository) GetByID(ctx context.Context, id string) (*entity.Issue, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Issue), args.Error(1)
}

func (m *MockIssueRepository) ListByTeam(ctx context.Context, teamID string, filter port.IssueFilter) ([]*entity.Issue, int, error) {
	args := m.Called(ctx, teamID, filter)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]*entity.Issue), args.Int(1), args.Error(2)
}

func (m *MockIssueRepository) ListSubIssues(ctx context.Context, parentID string) ([]*entity.Issue, error) {
	args := m.Called(ctx, parentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Issue), args.Error(1)
}

func (m *MockIssueRepository) Update(ctx context.Context, i *entity.Issue) error {
	args := m.Called(ctx, i)
	return args.Error(0)
}

func (m *MockIssueRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockCommentRepository mocks port.CommentRepository.
type MockCommentRepository struct {
	mock.Mock
}

func (m *MockCommentRepository) Create(ctx context.Context, c *entity.Comment) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockCommentRepository) GetByID(ctx context.Context, id string) (*entity.Comment, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Comment), args.Error(1)
}

func (m *MockCommentRepository) ListByIssue(ctx context.Context, issueID string) ([]*entity.Comment, error) {
	args := m.Called(ctx, issueID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Comment), args.Error(1)
}

func (m *MockCommentRepository) Update(ctx context.Context, c *entity.Comment) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockCommentRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockNotificationRepository mocks port.NotificationRepository.
type MockNotificationRepository struct {
	mock.Mock
}

func (m *MockNotificationRepository) Create(ctx context.Context, n *entity.Notification) error {
	args := m.Called(ctx, n)
	return args.Error(0)
}

func (m *MockNotificationRepository) GetByID(ctx context.Context, id string) (*entity.Notification, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Notification), args.Error(1)
}

func (m *MockNotificationRepository) ListByUser(ctx context.Context, userID string, onlyUnread bool) ([]*entity.Notification, error) {
	args := m.Called(ctx, userID, onlyUnread)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Notification), args.Error(1)
}

func (m *MockNotificationRepository) MarkRead(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockNotificationRepository) MarkAllRead(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// MockIssueLabelRepository mocks port.IssueLabelRepository.
type MockIssueLabelRepository struct {
	mock.Mock
}

func (m *MockIssueLabelRepository) Add(ctx context.Context, il *entity.IssueLabel) error {
	args := m.Called(ctx, il)
	return args.Error(0)
}

func (m *MockIssueLabelRepository) Remove(ctx context.Context, issueID, labelID string) error {
	args := m.Called(ctx, issueID, labelID)
	return args.Error(0)
}

func (m *MockIssueLabelRepository) ListByIssue(ctx context.Context, issueID string) ([]*entity.IssueLabel, error) {
	args := m.Called(ctx, issueID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.IssueLabel), args.Error(1)
}

// MockIssueRelationRepository mocks port.IssueRelationRepository.
type MockIssueRelationRepository struct {
	mock.Mock
}

func (m *MockIssueRelationRepository) Create(ctx context.Context, r *entity.IssueRelation) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *MockIssueRelationRepository) ListByIssue(ctx context.Context, issueID string) ([]*entity.IssueRelation, error) {
	args := m.Called(ctx, issueID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.IssueRelation), args.Error(1)
}

func (m *MockIssueRelationRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockCycleRepository mocks port.CycleRepository.
type MockCycleRepository struct {
	mock.Mock
}

func (m *MockCycleRepository) Create(ctx context.Context, c *entity.Cycle) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockCycleRepository) GetByID(ctx context.Context, id string) (*entity.Cycle, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Cycle), args.Error(1)
}

func (m *MockCycleRepository) ListByTeam(ctx context.Context, teamID string) ([]*entity.Cycle, error) {
	args := m.Called(ctx, teamID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Cycle), args.Error(1)
}

func (m *MockCycleRepository) ListActiveByTeam(ctx context.Context, teamID string) ([]*entity.Cycle, error) {
	args := m.Called(ctx, teamID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Cycle), args.Error(1)
}

func (m *MockCycleRepository) Update(ctx context.Context, c *entity.Cycle) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockCycleRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCycleRepository) HasOverlap(ctx context.Context, teamID string, start, end interface{}, excludeID string) (bool, error) {
	args := m.Called(ctx, teamID, start, end, excludeID)
	return args.Bool(0), args.Error(1)
}

func (m *MockCycleRepository) NextNumber(ctx context.Context, teamID string) (int, error) {
	args := m.Called(ctx, teamID)
	return args.Int(0), args.Error(1)
}

// MockCycleIssueRepository mocks port.CycleIssueRepository.
type MockCycleIssueRepository struct {
	mock.Mock
}

func (m *MockCycleIssueRepository) Add(ctx context.Context, ci *entity.CycleIssue) error {
	args := m.Called(ctx, ci)
	return args.Error(0)
}

func (m *MockCycleIssueRepository) Remove(ctx context.Context, cycleID, issueID string) error {
	args := m.Called(ctx, cycleID, issueID)
	return args.Error(0)
}

func (m *MockCycleIssueRepository) ListByCycle(ctx context.Context, cycleID string) ([]*entity.CycleIssue, error) {
	args := m.Called(ctx, cycleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.CycleIssue), args.Error(1)
}

func (m *MockCycleIssueRepository) ListActiveCyclesForIssue(ctx context.Context, issueID string) ([]*entity.CycleIssue, error) {
	args := m.Called(ctx, issueID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.CycleIssue), args.Error(1)
}

// MockProjectRepository mocks port.ProjectRepository.
type MockProjectRepository struct {
	mock.Mock
}

func (m *MockProjectRepository) Create(ctx context.Context, p *entity.Project) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockProjectRepository) GetByID(ctx context.Context, id string) (*entity.Project, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Project), args.Error(1)
}

func (m *MockProjectRepository) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Project, error) {
	args := m.Called(ctx, workspaceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Project), args.Error(1)
}

func (m *MockProjectRepository) Update(ctx context.Context, p *entity.Project) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockProjectRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockProjectMemberRepository mocks port.ProjectMemberRepository.
type MockProjectMemberRepository struct {
	mock.Mock
}

func (m *MockProjectMemberRepository) Add(ctx context.Context, mem *entity.ProjectMember) error {
	args := m.Called(ctx, mem)
	return args.Error(0)
}

func (m *MockProjectMemberRepository) List(ctx context.Context, projectID string) ([]*entity.ProjectMember, error) {
	args := m.Called(ctx, projectID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.ProjectMember), args.Error(1)
}

func (m *MockProjectMemberRepository) Remove(ctx context.Context, projectID, userID string) error {
	args := m.Called(ctx, projectID, userID)
	return args.Error(0)
}

// MockMilestoneRepository mocks port.MilestoneRepository.
type MockMilestoneRepository struct {
	mock.Mock
}

func (m *MockMilestoneRepository) Create(ctx context.Context, ms *entity.Milestone) error {
	args := m.Called(ctx, ms)
	return args.Error(0)
}

func (m *MockMilestoneRepository) GetByID(ctx context.Context, id string) (*entity.Milestone, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Milestone), args.Error(1)
}

func (m *MockMilestoneRepository) ListByProject(ctx context.Context, projectID string) ([]*entity.Milestone, error) {
	args := m.Called(ctx, projectID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Milestone), args.Error(1)
}

func (m *MockMilestoneRepository) Update(ctx context.Context, ms *entity.Milestone) error {
	args := m.Called(ctx, ms)
	return args.Error(0)
}

func (m *MockMilestoneRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockLabelRepository mocks port.LabelRepository.
type MockLabelRepository struct {
	mock.Mock
}

func (m *MockLabelRepository) Create(ctx context.Context, l *entity.Label) error {
	args := m.Called(ctx, l)
	return args.Error(0)
}

func (m *MockLabelRepository) GetByID(ctx context.Context, id string) (*entity.Label, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Label), args.Error(1)
}

func (m *MockLabelRepository) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Label, error) {
	args := m.Called(ctx, workspaceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Label), args.Error(1)
}

func (m *MockLabelRepository) Update(ctx context.Context, l *entity.Label) error {
	args := m.Called(ctx, l)
	return args.Error(0)
}

func (m *MockLabelRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockInviteRepository mocks port.InviteRepository.
type MockInviteRepository struct {
	mock.Mock
}

func (m *MockInviteRepository) Create(ctx context.Context, i *entity.Invite) error {
	args := m.Called(ctx, i)
	return args.Error(0)
}

func (m *MockInviteRepository) GetByToken(ctx context.Context, token string) (*entity.Invite, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Invite), args.Error(1)
}

func (m *MockInviteRepository) GetByID(ctx context.Context, id string) (*entity.Invite, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Invite), args.Error(1)
}

func (m *MockInviteRepository) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Invite, error) {
	args := m.Called(ctx, workspaceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Invite), args.Error(1)
}

func (m *MockInviteRepository) Accept(ctx context.Context, token string) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}
