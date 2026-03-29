package project

import (
	"context"
	"fmt"
	"time"

	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.ProjectService.
type Service struct {
	projectRepo port.ProjectRepository
	memberRepo  port.ProjectMemberRepository
}

func New(projectRepo port.ProjectRepository, memberRepo port.ProjectMemberRepository) *Service {
	return &Service{projectRepo: projectRepo, memberRepo: memberRepo}
}

func (s *Service) Create(ctx context.Context, workspaceID string, input port.CreateProjectInput) (*entity.Project, error) {
	status := input.Status
	if status == "" {
		status = entity.ProjectStatusBacklog
	}

	p := &entity.Project{
		WorkspaceID: workspaceID,
		TeamID:      input.TeamID,
		Name:        input.Name,
		Description: input.Description,
		Status:      status,
		LeadID:      input.LeadID,
	}

	if input.TargetDate != nil && *input.TargetDate != "" {
		t, err := time.Parse("2006-01-02", *input.TargetDate)
		if err != nil {
			return nil, fmt.Errorf("project.create parse target_date: %w", err)
		}
		p.TargetDate = &t
	}

	if err := s.projectRepo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.Project, error) {
	return s.projectRepo.GetByID(ctx, id)
}

func (s *Service) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Project, error) {
	return s.projectRepo.ListByWorkspace(ctx, workspaceID)
}

func (s *Service) Update(ctx context.Context, id string, input port.UpdateProjectInput) (*entity.Project, error) {
	p, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		p.Name = input.Name
	}
	if input.Description != "" {
		p.Description = input.Description
	}
	if input.Status != "" {
		p.Status = input.Status
	}
	if input.LeadID != nil {
		p.LeadID = input.LeadID
	}
	if input.TargetDate != nil {
		if *input.TargetDate == "" {
			p.TargetDate = nil
		} else {
			t, err := time.Parse("2006-01-02", *input.TargetDate)
			if err != nil {
				return nil, fmt.Errorf("project.update parse target_date: %w", err)
			}
			p.TargetDate = &t
		}
	}
	if err := s.projectRepo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.projectRepo.Delete(ctx, id)
}

func (s *Service) AddMember(ctx context.Context, projectID, userID string) error {
	m := &entity.ProjectMember{ProjectID: projectID, UserID: userID}
	return s.memberRepo.Add(ctx, m)
}

func (s *Service) ListMembers(ctx context.Context, projectID string) ([]*entity.ProjectMember, error) {
	return s.memberRepo.List(ctx, projectID)
}

func (s *Service) RemoveMember(ctx context.Context, projectID, userID string) error {
	return s.memberRepo.Remove(ctx, projectID, userID)
}
