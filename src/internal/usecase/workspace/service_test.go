package workspace_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/internal/usecase/workspace"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate_HappyPath(t *testing.T) {
	wsRepo := &testmock.MockWorkspaceRepository{}
	memberRepo := &testmock.MockWorkspaceMemberRepository{}

	wsRepo.On("GetBySlug", mock.Anything, "my-workspace").Return(nil, apperror.ErrNotFound)
	wsRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Workspace")).Return(nil)
	memberRepo.On("Add", mock.Anything, mock.AnythingOfType("*entity.WorkspaceMember")).Return(nil)

	svc := workspace.New(wsRepo, memberRepo)
	w, err := svc.Create(context.Background(), "user1", port.CreateWorkspaceInput{
		Name: "My Workspace",
		Slug: "my-workspace",
	})

	assert.NoError(t, err)
	assert.NotNil(t, w)
	assert.Equal(t, "My Workspace", w.Name)
	wsRepo.AssertExpectations(t)
}

func TestCreate_SlugConflict(t *testing.T) {
	wsRepo := &testmock.MockWorkspaceRepository{}
	memberRepo := &testmock.MockWorkspaceMemberRepository{}

	existing := &entity.Workspace{ID: "wid1", Slug: "my-workspace"}
	wsRepo.On("GetBySlug", mock.Anything, "my-workspace").Return(existing, nil)

	svc := workspace.New(wsRepo, memberRepo)
	_, err := svc.Create(context.Background(), "user1", port.CreateWorkspaceInput{
		Name: "My Workspace",
		Slug: "my-workspace",
	})

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrConflict))
}

func TestDelete_NotOwner(t *testing.T) {
	wsRepo := &testmock.MockWorkspaceRepository{}
	memberRepo := &testmock.MockWorkspaceMemberRepository{}

	member := &entity.WorkspaceMember{WorkspaceID: "wid1", UserID: "uid1", Role: entity.WorkspaceRoleMember}
	memberRepo.On("Get", mock.Anything, "wid1", "uid1").Return(member, nil)

	svc := workspace.New(wsRepo, memberRepo)
	err := svc.Delete(context.Background(), "wid1", "uid1")

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrForbidden))
}

func TestDelete_Owner(t *testing.T) {
	wsRepo := &testmock.MockWorkspaceRepository{}
	memberRepo := &testmock.MockWorkspaceMemberRepository{}

	member := &entity.WorkspaceMember{WorkspaceID: "wid1", UserID: "uid1", Role: entity.WorkspaceRoleOwner}
	memberRepo.On("Get", mock.Anything, "wid1", "uid1").Return(member, nil)
	wsRepo.On("Delete", mock.Anything, "wid1").Return(nil)

	svc := workspace.New(wsRepo, memberRepo)
	err := svc.Delete(context.Background(), "wid1", "uid1")
	assert.NoError(t, err)
}
