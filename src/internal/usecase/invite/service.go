package invite

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
)

// Service implements port.InviteService.
type Service struct {
	inviteRepo    port.InviteRepository
	memberRepo    port.WorkspaceMemberRepository
	workspaceRepo port.WorkspaceRepository
	email         port.EmailService
	baseURL       string
}

func New(
	inviteRepo port.InviteRepository,
	memberRepo port.WorkspaceMemberRepository,
	workspaceRepo port.WorkspaceRepository,
	email port.EmailService,
	baseURL string,
) *Service {
	return &Service{
		inviteRepo:    inviteRepo,
		memberRepo:    memberRepo,
		workspaceRepo: workspaceRepo,
		email:         email,
		baseURL:       baseURL,
	}
}

func (s *Service) Create(ctx context.Context, workspaceID, inviterID string, input port.CreateInviteInput) (*entity.Invite, error) {
	i := &entity.Invite{
		WorkspaceID: workspaceID,
		Email:       input.Email,
		Role:        input.Role,
		Token:       uuid.New().String(),
		InvitedBy:   inviterID,
		ExpiresAt:   time.Now().Add(7 * 24 * time.Hour),
	}
	if err := s.inviteRepo.Create(ctx, i); err != nil {
		return nil, err
	}

	link := fmt.Sprintf("%s/invite/%s", s.baseURL, i.Token)
	body := fmt.Sprintf(`<p>You've been invited to join a workspace. <a href="%s">Accept invite</a></p>`, link)
	_ = s.email.Send(ctx, i.Email, "You've been invited", body)

	return i, nil
}

func (s *Service) GetByToken(ctx context.Context, token string) (*entity.Invite, error) {
	i, err := s.inviteRepo.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if time.Now().After(i.ExpiresAt) {
		return nil, apperror.New(apperror.ErrBadRequest, "invite has expired")
	}
	return i, nil
}

func (s *Service) Accept(ctx context.Context, token, userID string) error {
	i, err := s.inviteRepo.GetByToken(ctx, token)
	if err != nil {
		return err
	}
	if i.AcceptedAt != nil {
		return apperror.New(apperror.ErrBadRequest, "invite already accepted")
	}
	if time.Now().After(i.ExpiresAt) {
		return apperror.New(apperror.ErrBadRequest, "invite has expired")
	}

	// add user as workspace member
	m := &entity.WorkspaceMember{
		WorkspaceID: i.WorkspaceID,
		UserID:      userID,
		Role:        i.Role,
	}
	if err := s.memberRepo.Add(ctx, m); err != nil {
		return fmt.Errorf("invite.accept add member: %w", err)
	}

	return s.inviteRepo.Accept(ctx, token)
}
