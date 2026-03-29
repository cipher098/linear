package notification_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/usecase/notification"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMarkRead_HappyPath(t *testing.T) {
	repo := &testmock.MockNotificationRepository{}

	n := &entity.Notification{ID: "nid1", UserID: "uid1"}
	repo.On("GetByID", mock.Anything, "nid1").Return(n, nil)
	repo.On("MarkRead", mock.Anything, "nid1").Return(nil)

	svc := notification.New(repo)
	err := svc.MarkRead(context.Background(), "nid1", "uid1")
	assert.NoError(t, err)
}

func TestMarkRead_NotOwner(t *testing.T) {
	repo := &testmock.MockNotificationRepository{}

	n := &entity.Notification{ID: "nid1", UserID: "uid1"}
	repo.On("GetByID", mock.Anything, "nid1").Return(n, nil)

	svc := notification.New(repo)
	err := svc.MarkRead(context.Background(), "nid1", "other-user")

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrForbidden))
}
