package milestone_test

import (
	"context"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/internal/usecase/milestone"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate_HappyPath(t *testing.T) {
	repo := &testmock.MockMilestoneRepository{}
	repo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Milestone")).Return(nil)

	svc := milestone.New(repo)
	m, err := svc.Create(context.Background(), "pid1", port.CreateMilestoneInput{
		Name: "v1.0",
	})

	assert.NoError(t, err)
	assert.NotNil(t, m)
	assert.Equal(t, entity.MilestoneStatusBacklog, m.Status)
}

func TestGetByID_NotFound(t *testing.T) {
	repo := &testmock.MockMilestoneRepository{}
	repo.On("GetByID", mock.Anything, "mid-not-found").Return(nil, apperror.ErrNotFound)

	svc := milestone.New(repo)
	_, err := svc.GetByID(context.Background(), "mid-not-found")

	assert.Error(t, err)
	assert.ErrorIs(t, err, apperror.ErrNotFound)
}
