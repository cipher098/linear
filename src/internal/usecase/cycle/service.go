package cycle

import (
	"context"
	"fmt"
	"time"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.CycleService.
type Service struct {
	cycleRepo      port.CycleRepository
	cycleIssueRepo port.CycleIssueRepository
}

func New(cycleRepo port.CycleRepository, cycleIssueRepo port.CycleIssueRepository) *Service {
	return &Service{cycleRepo: cycleRepo, cycleIssueRepo: cycleIssueRepo}
}

func (s *Service) Create(ctx context.Context, teamID string, input port.CreateCycleInput) (*entity.Cycle, error) {
	start, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return nil, fmt.Errorf("cycle.create parse start_date: %w", err)
	}
	end, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return nil, fmt.Errorf("cycle.create parse end_date: %w", err)
	}
	if !end.After(start) {
		return nil, apperror.New(apperror.ErrBadRequest, "end_date must be after start_date")
	}

	// check for overlapping cycles
	overlap, err := s.cycleRepo.HasOverlap(ctx, teamID, start, end, "")
	if err != nil {
		return nil, fmt.Errorf("cycle.create overlap check: %w", err)
	}
	if overlap {
		return nil, apperror.New(apperror.ErrConflict, "cycle dates overlap with an existing cycle")
	}

	num, err := s.cycleRepo.NextNumber(ctx, teamID)
	if err != nil {
		return nil, fmt.Errorf("cycle.create next number: %w", err)
	}

	c := &entity.Cycle{
		TeamID:      teamID,
		Number:      num,
		Name:        input.Name,
		Description: input.Description,
		StartDate:   start,
		EndDate:     end,
		Status:      entity.CycleStatusDraft,
	}
	if err := s.cycleRepo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.Cycle, error) {
	return s.cycleRepo.GetByID(ctx, id)
}

func (s *Service) ListByTeam(ctx context.Context, teamID string) ([]*entity.Cycle, error) {
	return s.cycleRepo.ListByTeam(ctx, teamID)
}

func (s *Service) Update(ctx context.Context, id string, input port.UpdateCycleInput) (*entity.Cycle, error) {
	c, err := s.cycleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		c.Name = input.Name
	}
	if input.Description != "" {
		c.Description = input.Description
	}
	if input.Status != "" {
		c.Status = input.Status
	}
	if input.StartDate != "" {
		t, err := time.Parse("2006-01-02", input.StartDate)
		if err != nil {
			return nil, fmt.Errorf("cycle.update parse start_date: %w", err)
		}
		c.StartDate = t
	}
	if input.EndDate != "" {
		t, err := time.Parse("2006-01-02", input.EndDate)
		if err != nil {
			return nil, fmt.Errorf("cycle.update parse end_date: %w", err)
		}
		c.EndDate = t
	}
	if err := s.cycleRepo.Update(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.cycleRepo.Delete(ctx, id)
}

func (s *Service) AddIssue(ctx context.Context, cycleID, issueID string) error {
	ci := &entity.CycleIssue{CycleID: cycleID, IssueID: issueID}
	return s.cycleIssueRepo.Add(ctx, ci)
}

func (s *Service) RemoveIssue(ctx context.Context, cycleID, issueID string) error {
	return s.cycleIssueRepo.Remove(ctx, cycleID, issueID)
}
