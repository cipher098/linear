package issue_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/internal/usecase/issue"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newService(
	issueRepo *testmock.MockIssueRepository,
	labelRepo *testmock.MockIssueLabelRepository,
	relRepo *testmock.MockIssueRelationRepository,
	cycleIssueRepo *testmock.MockCycleIssueRepository,
	cycleRepo *testmock.MockCycleRepository,
	notifSvc *mockNotifSvc,
	queue *testmock.MockJobQueue,
) *issue.Service {
	return issue.New(issueRepo, labelRepo, relRepo, cycleIssueRepo, cycleRepo, notifSvc, queue)
}

// minimal mock for notification service
type mockNotifSvc struct{ mock.Mock }

func (m *mockNotifSvc) ListForUser(ctx context.Context, userID string, onlyUnread bool) ([]*entity.Notification, error) {
	return nil, nil
}
func (m *mockNotifSvc) MarkRead(ctx context.Context, id, userID string) error { return nil }
func (m *mockNotifSvc) MarkAllRead(ctx context.Context, userID string) error  { return nil }
func (m *mockNotifSvc) Create(ctx context.Context, n *entity.Notification) error {
	args := m.Called(ctx, n)
	return args.Error(0)
}

func TestCreate_HappyPath(t *testing.T) {
	issueRepo := &testmock.MockIssueRepository{}
	labelRepo := &testmock.MockIssueLabelRepository{}
	relRepo := &testmock.MockIssueRelationRepository{}
	cycleIssueRepo := &testmock.MockCycleIssueRepository{}
	cycleRepo := &testmock.MockCycleRepository{}
	notifSvc := &mockNotifSvc{}
	queue := &testmock.MockJobQueue{}

	issueRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Issue")).Return(nil)

	svc := newService(issueRepo, labelRepo, relRepo, cycleIssueRepo, cycleRepo, notifSvc, queue)
	i, err := svc.Create(context.Background(), "tid1", "uid1", port.CreateIssueInput{
		Title: "Fix bug",
	})

	assert.NoError(t, err)
	assert.NotNil(t, i)
	assert.Equal(t, entity.IssueStatusBacklog, i.Status)
}

func TestCreate_NotFound(t *testing.T) {
	issueRepo := &testmock.MockIssueRepository{}
	labelRepo := &testmock.MockIssueLabelRepository{}
	relRepo := &testmock.MockIssueRelationRepository{}
	cycleIssueRepo := &testmock.MockCycleIssueRepository{}
	cycleRepo := &testmock.MockCycleRepository{}
	notifSvc := &mockNotifSvc{}
	queue := &testmock.MockJobQueue{}

	issueRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Issue")).Return(apperror.ErrInternal)

	svc := newService(issueRepo, labelRepo, relRepo, cycleIssueRepo, cycleRepo, notifSvc, queue)
	_, err := svc.Create(context.Background(), "tid1", "uid1", port.CreateIssueInput{
		Title: "Fix bug",
	})

	assert.Error(t, err)
}

func TestAddRelation_SameIssue(t *testing.T) {
	issueRepo := &testmock.MockIssueRepository{}
	labelRepo := &testmock.MockIssueLabelRepository{}
	relRepo := &testmock.MockIssueRelationRepository{}
	cycleIssueRepo := &testmock.MockCycleIssueRepository{}
	cycleRepo := &testmock.MockCycleRepository{}
	notifSvc := &mockNotifSvc{}
	queue := &testmock.MockJobQueue{}

	svc := newService(issueRepo, labelRepo, relRepo, cycleIssueRepo, cycleRepo, notifSvc, queue)
	_, err := svc.AddRelation(context.Background(), "iid1", "iid1", entity.RelationRelatesTo)

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrBadRequest))
}
