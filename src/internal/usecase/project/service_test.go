package project_test

import (
	"context"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/internal/usecase/project"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate_HappyPath(t *testing.T) {
	projectRepo := &testmock.MockProjectRepository{}
	memberRepo := &testmock.MockProjectMemberRepository{}

	projectRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Project")).Return(nil)

	svc := project.New(projectRepo, memberRepo)
	p, err := svc.Create(context.Background(), "wid1", port.CreateProjectInput{
		Name: "Project Alpha",
	})

	assert.NoError(t, err)
	assert.NotNil(t, p)
	assert.Equal(t, entity.ProjectStatusBacklog, p.Status)
}

func TestGetByID_NotFound(t *testing.T) {
	projectRepo := &testmock.MockProjectRepository{}
	memberRepo := &testmock.MockProjectMemberRepository{}

	projectRepo.On("GetByID", mock.Anything, "not-found").Return(nil, apperror.ErrNotFound)

	svc := project.New(projectRepo, memberRepo)
	_, err := svc.GetByID(context.Background(), "not-found")

	assert.Error(t, err)
	assert.ErrorIs(t, err, apperror.ErrNotFound)
}
