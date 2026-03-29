package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"golang.org/x/crypto/bcrypt"
)

const (
	refreshKeyPrefix    = "refresh:"
	resetPasswordPrefix = "reset_pwd:"
	resetPasswordTTL    = 1 * time.Hour
)

// Service implements port.AuthService.
type Service struct {
	userRepo port.UserRepository
	token    port.TokenService
	cache    port.CacheService
	email    port.EmailService
	baseURL  string
	refreshTTLDays int
}

// New creates a new auth service.
func New(
	userRepo port.UserRepository,
	token port.TokenService,
	cache port.CacheService,
	email port.EmailService,
	baseURL string,
	refreshTTLDays int,
) *Service {
	return &Service{
		userRepo:       userRepo,
		token:          token,
		cache:          cache,
		email:          email,
		baseURL:        baseURL,
		refreshTTLDays: refreshTTLDays,
	}
}

func (s *Service) Register(ctx context.Context, input port.RegisterInput) (*port.AuthOutput, error) {
	// Check if email already exists
	existing, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil && !errors.Is(err, apperror.ErrNotFound) {
		return nil, fmt.Errorf("auth.register: %w", err)
	}
	if existing != nil {
		return nil, apperror.New(apperror.ErrConflict, "email already registered")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("auth.register hash: %w", err)
	}

	u := &entity.User{
		Email:        input.Email,
		Name:         input.Name,
		PasswordHash: string(hash),
	}
	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, err
	}

	return s.issueTokens(ctx, u)
}

func (s *Service) Login(ctx context.Context, input port.LoginInput) (*port.AuthOutput, error) {
	u, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, apperror.ErrNotFound) {
			return nil, apperror.New(apperror.ErrUnauthorized, "invalid credentials")
		}
		return nil, fmt.Errorf("auth.login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(input.Password)); err != nil {
		return nil, apperror.New(apperror.ErrUnauthorized, "invalid credentials")
	}

	return s.issueTokens(ctx, u)
}

func (s *Service) Refresh(ctx context.Context, input port.RefreshInput) (*port.AuthOutput, error) {
	userID, tokenID, err := s.token.ValidateRefreshToken(input.RefreshToken)
	if err != nil {
		return nil, apperror.New(apperror.ErrUnauthorized, "invalid refresh token")
	}

	key := fmt.Sprintf("%s%s:%s", refreshKeyPrefix, userID, tokenID)
	exists, err := s.cache.Exists(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("auth.refresh cache: %w", err)
	}
	if !exists {
		return nil, apperror.New(apperror.ErrUnauthorized, "refresh token revoked")
	}

	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("auth.refresh user: %w", err)
	}

	// revoke old token
	_ = s.cache.Delete(ctx, key)

	return s.issueTokens(ctx, u)
}

func (s *Service) Logout(ctx context.Context, userID, tokenID string) error {
	key := fmt.Sprintf("%s%s:%s", refreshKeyPrefix, userID, tokenID)
	return s.cache.Delete(ctx, key)
}

func (s *Service) ForgotPassword(ctx context.Context, input port.ForgotPasswordInput) error {
	u, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		// don't reveal whether email exists
		if errors.Is(err, apperror.ErrNotFound) {
			return nil
		}
		return fmt.Errorf("auth.forgotPassword: %w", err)
	}

	token := uuid.New().String()
	key := fmt.Sprintf("%s%s", resetPasswordPrefix, token)
	if err := s.cache.Set(ctx, key, u.ID, resetPasswordTTL); err != nil {
		return fmt.Errorf("auth.forgotPassword cache: %w", err)
	}

	link := fmt.Sprintf("%s/reset-password?token=%s", s.baseURL, token)
	body := fmt.Sprintf(`<p>Click <a href="%s">here</a> to reset your password. Link expires in 1 hour.</p>`, link)
	_ = s.email.Send(ctx, u.Email, "Reset your password", body)
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, input port.ResetPasswordInput) error {
	key := fmt.Sprintf("%s%s", resetPasswordPrefix, input.Token)
	userID, err := s.cache.Get(ctx, key)
	if err != nil {
		return apperror.New(apperror.ErrBadRequest, "invalid or expired reset token")
	}

	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("auth.resetPassword user: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("auth.resetPassword hash: %w", err)
	}
	u.PasswordHash = string(hash)

	// We use a direct db update for password change
	if err := s.userRepo.Update(ctx, u); err != nil {
		return fmt.Errorf("auth.resetPassword update: %w", err)
	}

	_ = s.cache.Delete(ctx, key)
	return nil
}

func (s *Service) issueTokens(ctx context.Context, u *entity.User) (*port.AuthOutput, error) {
	accessToken, err := s.token.GenerateAccessToken(u.ID, u.Email)
	if err != nil {
		return nil, fmt.Errorf("auth.issueTokens access: %w", err)
	}

	refreshToken, tokenID, err := s.token.GenerateRefreshToken(u.ID)
	if err != nil {
		return nil, fmt.Errorf("auth.issueTokens refresh: %w", err)
	}

	key := fmt.Sprintf("%s%s:%s", refreshKeyPrefix, u.ID, tokenID)
	ttl := time.Duration(s.refreshTTLDays) * 24 * time.Hour
	if err := s.cache.Set(ctx, key, "1", ttl); err != nil {
		return nil, fmt.Errorf("auth.issueTokens cache: %w", err)
	}

	return &port.AuthOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         u,
	}, nil
}
