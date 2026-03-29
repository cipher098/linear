package label

import (
	"context"

	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.LabelService.
type Service struct {
	repo port.LabelRepository
}

func New(repo port.LabelRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, workspaceID string, input port.CreateLabelInput) (*entity.Label, error) {
	l := &entity.Label{
		WorkspaceID: workspaceID,
		Name:        input.Name,
		Color:       input.Color,
	}
	if err := s.repo.Create(ctx, l); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.Label, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListByWorkspace(ctx context.Context, workspaceID string) ([]*entity.Label, error) {
	return s.repo.ListByWorkspace(ctx, workspaceID)
}

func (s *Service) Update(ctx context.Context, id string, input port.UpdateLabelInput) (*entity.Label, error) {
	l, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		l.Name = input.Name
	}
	if input.Color != "" {
		l.Color = input.Color
	}
	if err := s.repo.Update(ctx, l); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
