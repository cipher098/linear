package notification

import (
	"context"
	"fmt"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.NotificationService.
type Service struct {
	repo port.NotificationRepository
}

func New(repo port.NotificationRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, n *entity.Notification) error {
	return s.repo.Create(ctx, n)
}

func (s *Service) ListForUser(ctx context.Context, userID string, onlyUnread bool) ([]*entity.Notification, error) {
	return s.repo.ListByUser(ctx, userID, onlyUnread)
}

func (s *Service) MarkRead(ctx context.Context, id, userID string) error {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("notification.markRead get: %w", err)
	}
	if n.UserID != userID {
		return apperror.New(apperror.ErrForbidden, "not your notification")
	}
	return s.repo.MarkRead(ctx, id)
}

func (s *Service) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}
