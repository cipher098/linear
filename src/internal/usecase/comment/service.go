package comment

import (
	"context"
	"fmt"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.CommentService.
type Service struct {
	commentRepo port.CommentRepository
	issueRepo   port.IssueRepository
	notifSvc    port.NotificationService
	queue       port.JobQueue
}

func New(
	commentRepo port.CommentRepository,
	issueRepo port.IssueRepository,
	notifSvc port.NotificationService,
	queue port.JobQueue,
) *Service {
	return &Service{commentRepo: commentRepo, issueRepo: issueRepo, notifSvc: notifSvc, queue: queue}
}

func (s *Service) Create(ctx context.Context, issueID, userID string, input port.CreateCommentInput) (*entity.Comment, error) {
	c := &entity.Comment{
		IssueID:  issueID,
		UserID:   userID,
		Body:     input.Body,
		ParentID: input.ParentID,
	}
	if err := s.commentRepo.Create(ctx, c); err != nil {
		return nil, err
	}

	// send notifications
	issue, err := s.issueRepo.GetByID(ctx, issueID)
	if err != nil {
		return c, nil // non-fatal
	}

	notifyUsers := map[string]bool{}
	if issue.AssigneeID != nil && *issue.AssigneeID != userID {
		notifyUsers[*issue.AssigneeID] = true
	}
	if issue.CreatorID != userID {
		notifyUsers[issue.CreatorID] = true
	}

	for uid := range notifyUsers {
		notif := &entity.Notification{
			UserID:    uid,
			ActorID:   userID,
			Type:      entity.NotificationCommentAdded,
			IssueID:   &issueID,
			CommentID: &c.ID,
		}
		_ = s.notifSvc.Create(ctx, notif)
	}

	if len(notifyUsers) > 0 {
		_ = s.queue.Enqueue(ctx, "TypeNotifyCommentAdded", map[string]string{
			"comment_id": c.ID,
			"issue_id":   issueID,
			"actor_id":   userID,
		})
	}

	return c, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*entity.Comment, error) {
	return s.commentRepo.GetByID(ctx, id)
}

func (s *Service) ListByIssue(ctx context.Context, issueID string) ([]*entity.Comment, error) {
	return s.commentRepo.ListByIssue(ctx, issueID)
}

func (s *Service) Update(ctx context.Context, id, userID string, input port.UpdateCommentInput) (*entity.Comment, error) {
	c, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.UserID != userID {
		return nil, apperror.New(apperror.ErrForbidden, "you can only edit your own comments")
	}
	c.Body = input.Body
	if err := s.commentRepo.Update(ctx, c); err != nil {
		return nil, fmt.Errorf("comment.update: %w", err)
	}
	return c, nil
}

func (s *Service) Delete(ctx context.Context, id, userID string) error {
	c, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if c.UserID != userID {
		return apperror.New(apperror.ErrForbidden, "you can only delete your own comments")
	}
	return s.commentRepo.Delete(ctx, id)
}
