package workspace

import (
	"context"
	"errors"
	"fmt"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.WorkspaceService.
type Service struct {
	workspaceRepo port.WorkspaceRepository
	memberRepo    port.WorkspaceMemberRepository
}

func New(workspaceRepo port.WorkspaceRepository, memberRepo port.WorkspaceMemberRepository) *Service {
	return &Service{workspaceRepo: workspaceRepo, memberRepo: memberRepo}
}

func (s *Service) Create(ctx context.Context, userID string, input port.CreateWorkspaceInput) (*entity.Workspace, error) {
	// check slug uniqueness
	existing, err := s.workspaceRepo.GetBySlug(ctx, input.Slug)
	if err != nil && !errors.Is(err, apperror.ErrNotFound) {
		return nil, fmt.Errorf("workspace.create slug check: %w", err)
	}
	if existing != nil {
		return nil, apperror.New(apperror.ErrConflict, "workspace slug already taken")
	}

	w := &entity.Workspace{
		Name:      input.Name,
		Slug:      input.Slug,
		LogoURL:   input.LogoURL,
		CreatedBy: userID,
	}
	if err := s.workspaceRepo.Create(ctx, w); err != nil {
		return nil, err
	}

	// add creator as owner
	member := &entity.WorkspaceMember{
		WorkspaceID: w.ID,
		UserID:      userID,
		Role:        entity.WorkspaceRoleOwner,
	}
	if err := s.memberRepo.Add(ctx, member); err != nil {
		return nil, fmt.Errorf("workspace.create add owner: %w", err)
	}

	return w, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.Workspace, error) {
	return s.workspaceRepo.GetByID(ctx, id)
}

func (s *Service) ListByUser(ctx context.Context, userID string) ([]*entity.Workspace, error) {
	return s.workspaceRepo.ListByUserID(ctx, userID)
}

func (s *Service) Update(ctx context.Context, id string, input port.UpdateWorkspaceInput) (*entity.Workspace, error) {
	w, err := s.workspaceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		w.Name = input.Name
	}
	if input.LogoURL != "" {
		w.LogoURL = input.LogoURL
	}
	if err := s.workspaceRepo.Update(ctx, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) Delete(ctx context.Context, id, userID string) error {
	// only owner can delete
	member, err := s.memberRepo.Get(ctx, id, userID)
	if err != nil {
		return fmt.Errorf("workspace.delete member check: %w", err)
	}
	if member.Role != entity.WorkspaceRoleOwner {
		return apperror.New(apperror.ErrForbidden, "only workspace owner can delete workspace")
	}
	return s.workspaceRepo.Delete(ctx, id)
}

func (s *Service) ListMembers(ctx context.Context, workspaceID string) ([]*entity.WorkspaceMember, error) {
	return s.memberRepo.List(ctx, workspaceID)
}

func (s *Service) RemoveMember(ctx context.Context, workspaceID, actorID, targetUserID string) error {
	actor, err := s.memberRepo.Get(ctx, workspaceID, actorID)
	if err != nil {
		return fmt.Errorf("workspace.removeMember actor check: %w", err)
	}
	if actor.Role == entity.WorkspaceRoleMember {
		return apperror.New(apperror.ErrForbidden, "insufficient permissions")
	}
	return s.memberRepo.Remove(ctx, workspaceID, targetUserID)
}

func (s *Service) UpdateMemberRole(ctx context.Context, workspaceID, actorID, targetUserID string, role entity.WorkspaceMemberRole) error {
	actor, err := s.memberRepo.Get(ctx, workspaceID, actorID)
	if err != nil {
		return fmt.Errorf("workspace.updateMemberRole actor check: %w", err)
	}
	if actor.Role != entity.WorkspaceRoleOwner && actor.Role != entity.WorkspaceRoleAdmin {
		return apperror.New(apperror.ErrForbidden, "insufficient permissions")
	}
	// cannot demote/promote owner
	target, err := s.memberRepo.Get(ctx, workspaceID, targetUserID)
	if err != nil {
		return fmt.Errorf("workspace.updateMemberRole target check: %w", err)
	}
	if target.Role == entity.WorkspaceRoleOwner {
		return apperror.New(apperror.ErrForbidden, "cannot change owner role")
	}
	return s.memberRepo.UpdateRole(ctx, workspaceID, targetUserID, role)
}
