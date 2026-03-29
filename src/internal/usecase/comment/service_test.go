package comment_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/internal/usecase/comment"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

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
	commentRepo := &testmock.MockCommentRepository{}
	issueRepo := &testmock.MockIssueRepository{}
	notifSvc := &mockNotifSvc{}
	queue := &testmock.MockJobQueue{}

	commentRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Comment")).Return(nil)
	issueRepo.On("GetByID", mock.Anything, "iid1").Return(nil, apperror.ErrNotFound)

	svc := comment.New(commentRepo, issueRepo, notifSvc, queue)
	c, err := svc.Create(context.Background(), "iid1", "uid1", port.CreateCommentInput{
		Body: "Great issue!",
	})

	assert.NoError(t, err)
	assert.NotNil(t, c)
	assert.Equal(t, "Great issue!", c.Body)
}

func TestUpdate_NotOwner(t *testing.T) {
	commentRepo := &testmock.MockCommentRepository{}
	issueRepo := &testmock.MockIssueRepository{}
	notifSvc := &mockNotifSvc{}
	queue := &testmock.MockJobQueue{}

	existing := &entity.Comment{ID: "cid1", IssueID: "iid1", UserID: "owner"}
	commentRepo.On("GetByID", mock.Anything, "cid1").Return(existing, nil)

	svc := comment.New(commentRepo, issueRepo, notifSvc, queue)
	_, err := svc.Update(context.Background(), "cid1", "other-user", port.UpdateCommentInput{Body: "hack"})

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrForbidden))
}
