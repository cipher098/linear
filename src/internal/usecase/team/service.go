package team

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.TeamService.
type Service struct {
	teamRepo   port.TeamRepository
	memberRepo port.TeamMemberRepository
}

func New(teamRepo port.TeamRepository, memberRepo port.TeamMemberRepository) *Service {
	return &Service{teamRepo: teamRepo, memberRepo: memberRepo}
}

func (s *Service) Create(ctx context.Context, workspaceID, userID string, input port.CreateTeamInput) (*entity.Team, error) {
	identifier := strings.ToUpper(input.Identifier)

	// check identifier uniqueness in workspace
	existing, err := s.teamRepo.GetByIdentifier(ctx, workspaceID, identifier)
	if err != nil && !errors.Is(err, apperror.ErrNotFound) {
		return nil, fmt.Errorf("team.create identifier check: %w", err)
	}
	if existing != nil {
		return nil, apperror.New(apperror.ErrConflict, "team identifier already used in this workspace")
	}

	t := &entity.Team{
		WorkspaceID: workspaceID,
		Name:        input.Name,
		Identifier:  identifier,
		Description: input.Description,
	}
	if err := s.teamRepo.Create(ctx, t); err != nil {
		return nil, err
	}

	// add creator as admin
	m := &entity.TeamMember{TeamID: t.ID, UserID: userID, Role: entity.TeamRoleAdmin}
	if err := s.memberRepo.Add(ctx, m); err != nil {
		return nil, fmt.Errorf("team.create add admin: %w", err)
	}

	return t, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.Team, error) {
	return s.teamRepo.GetByID(ctx, id)
}

func (s *Service) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Team, error) {
	return s.teamRepo.ListByWorkspace(ctx, workspaceID)
}

func (s *Service) Update(ctx context.Context, id string, input port.UpdateTeamInput) (*entity.Team, error) {
	t, err := s.teamRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		t.Name = input.Name
	}
	if input.Description != "" {
		t.Description = input.Description
	}
	if err := s.teamRepo.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.teamRepo.Delete(ctx, id)
}

func (s *Service) AddMember(ctx context.Context, teamID, userID string, role entity.TeamMemberRole) error {
	m := &entity.TeamMember{TeamID: teamID, UserID: userID, Role: role}
	return s.memberRepo.Add(ctx, m)
}

func (s *Service) ListMembers(ctx context.Context, teamID string) ([]*entity.TeamMember, error) {
	return s.memberRepo.List(ctx, teamID)
}

func (s *Service) RemoveMember(ctx context.Context, teamID, userID string) error {
	return s.memberRepo.Remove(ctx, teamID, userID)
}
