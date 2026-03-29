package user

import (
	"context"

	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.UserService.
type Service struct {
	userRepo port.UserRepository
}

func New(userRepo port.UserRepository) *Service {
	return &Service{userRepo: userRepo}
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.User, error) {
	return s.userRepo.GetByID(ctx, id)
}

func (s *Service) UpdateMe(ctx context.Context, id string, input port.UpdateUserInput) (*entity.User, error) {
	u, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		u.Name = input.Name
	}
	if input.AvatarURL != "" {
		u.AvatarURL = input.AvatarURL
	}
	if err := s.userRepo.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}
