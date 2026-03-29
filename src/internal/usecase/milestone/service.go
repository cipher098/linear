package milestone

import (
	"context"
	"fmt"
	"time"

	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.MilestoneService.
type Service struct {
	repo port.MilestoneRepository
}

func New(repo port.MilestoneRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, projectID string, input port.CreateMilestoneInput) (*entity.Milestone, error) {
	status := input.Status
	if status == "" {
		status = entity.MilestoneStatusBacklog
	}

	m := &entity.Milestone{
		ProjectID:   projectID,
		Name:        input.Name,
		Description: input.Description,
		Status:      status,
	}

	if input.DueDate != nil && *input.DueDate != "" {
		t, err := time.Parse("2006-01-02", *input.DueDate)
		if err != nil {
			return nil, fmt.Errorf("milestone.create parse due_date: %w", err)
		}
		m.DueDate = &t
	}

	if err := s.repo.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.Milestone, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListByProject(ctx context.Context, projectID string) ([]*entity.Milestone, error) {
	return s.repo.ListByProject(ctx, projectID)
}

func (s *Service) Update(ctx context.Context, id string, input port.UpdateMilestoneInput) (*entity.Milestone, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		m.Name = input.Name
	}
	if input.Description != "" {
		m.Description = input.Description
	}
	if input.Status != "" {
		m.Status = input.Status
	}
	if input.DueDate != nil {
		if *input.DueDate == "" {
			m.DueDate = nil
		} else {
			t, err := time.Parse("2006-01-02", *input.DueDate)
			if err != nil {
				return nil, fmt.Errorf("milestone.update parse due_date: %w", err)
			}
			m.DueDate = &t
		}
	}
	if err := s.repo.Update(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
