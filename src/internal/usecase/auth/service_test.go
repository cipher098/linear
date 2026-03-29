package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gothi/linear/src/internal/domain/apperror"
	"github.com/gothi/linear/src/internal/domain/entity"
	"github.com/gothi/linear/src/internal/domain/port"
	"github.com/gothi/linear/src/internal/usecase/auth"
	"github.com/gothi/linear/src/pkg/testmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

func newService(
	userRepo *testmock.MockUserRepository,
	token *testmock.MockTokenService,
	cache *testmock.MockCacheService,
	email *testmock.MockEmailService,
) *auth.Service {
	return auth.New(userRepo, token, cache, email, "http://localhost:3000", 30)
}

func TestRegister_HappyPath(t *testing.T) {
	userRepo := &testmock.MockUserRepository{}
	tokenSvc := &testmock.MockTokenService{}
	cacheSvc := &testmock.MockCacheService{}
	emailSvc := &testmock.MockEmailService{}

	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, apperror.ErrNotFound)
	userRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.User")).Return(nil)
	tokenSvc.On("GenerateAccessToken", mock.Anything, "test@example.com").Return("access_token", nil)
	tokenSvc.On("GenerateRefreshToken", mock.Anything).Return("refresh_token", "token_id", nil)
	cacheSvc.On("Set", mock.Anything, mock.AnythingOfType("string"), "1", mock.Anything).Return(nil)

	svc := newService(userRepo, tokenSvc, cacheSvc, emailSvc)
	out, err := svc.Register(context.Background(), port.RegisterInput{
		Email:    "test@example.com",
		Name:     "Test User",
		Password: "password123",
	})

	assert.NoError(t, err)
	assert.NotNil(t, out)
	assert.Equal(t, "access_token", out.AccessToken)
	userRepo.AssertExpectations(t)
}

func TestRegister_EmailAlreadyExists(t *testing.T) {
	userRepo := &testmock.MockUserRepository{}
	tokenSvc := &testmock.MockTokenService{}
	cacheSvc := &testmock.MockCacheService{}
	emailSvc := &testmock.MockEmailService{}

	existing := &entity.User{ID: "123", Email: "test@example.com"}
	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(existing, nil)

	svc := newService(userRepo, tokenSvc, cacheSvc, emailSvc)
	_, err := svc.Register(context.Background(), port.RegisterInput{
		Email:    "test@example.com",
		Name:     "Test User",
		Password: "password123",
	})

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrConflict))
}

func TestLogin_HappyPath(t *testing.T) {
	userRepo := &testmock.MockUserRepository{}
	tokenSvc := &testmock.MockTokenService{}
	cacheSvc := &testmock.MockCacheService{}
	emailSvc := &testmock.MockEmailService{}

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	u := &entity.User{ID: "uid1", Email: "test@example.com", PasswordHash: string(hash)}

	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(u, nil)
	tokenSvc.On("GenerateAccessToken", "uid1", "test@example.com").Return("access_token", nil)
	tokenSvc.On("GenerateRefreshToken", "uid1").Return("refresh_token", "token_id", nil)
	cacheSvc.On("Set", mock.Anything, mock.AnythingOfType("string"), "1", mock.Anything).Return(nil)

	svc := newService(userRepo, tokenSvc, cacheSvc, emailSvc)
	out, err := svc.Login(context.Background(), port.LoginInput{
		Email:    "test@example.com",
		Password: "password123",
	})

	assert.NoError(t, err)
	assert.NotNil(t, out)
	assert.Equal(t, "access_token", out.AccessToken)
}

func TestLogin_WrongPassword(t *testing.T) {
	userRepo := &testmock.MockUserRepository{}
	tokenSvc := &testmock.MockTokenService{}
	cacheSvc := &testmock.MockCacheService{}
	emailSvc := &testmock.MockEmailService{}

	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	u := &entity.User{ID: "uid1", Email: "test@example.com", PasswordHash: string(hash)}

	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(u, nil)

	svc := newService(userRepo, tokenSvc, cacheSvc, emailSvc)
	_, err := svc.Login(context.Background(), port.LoginInput{
		Email:    "test@example.com",
		Password: "wrongpassword",
	})

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrUnauthorized))
}

func TestLogout_HappyPath(t *testing.T) {
	userRepo := &testmock.MockUserRepository{}
	tokenSvc := &testmock.MockTokenService{}
	cacheSvc := &testmock.MockCacheService{}
	emailSvc := &testmock.MockEmailService{}

	cacheSvc.On("Delete", mock.Anything, "refresh:uid1:tid1").Return(nil)

	svc := newService(userRepo, tokenSvc, cacheSvc, emailSvc)
	err := svc.Logout(context.Background(), "uid1", "tid1")
	assert.NoError(t, err)
}

func TestRefresh_InvalidToken(t *testing.T) {
	userRepo := &testmock.MockUserRepository{}
	tokenSvc := &testmock.MockTokenService{}
	cacheSvc := &testmock.MockCacheService{}
	emailSvc := &testmock.MockEmailService{}

	tokenSvc.On("ValidateRefreshToken", "bad_token").Return("", "", errors.New("invalid"))

	svc := newService(userRepo, tokenSvc, cacheSvc, emailSvc)
	_, err := svc.Refresh(context.Background(), port.RefreshInput{RefreshToken: "bad_token"})

	assert.Error(t, err)
	assert.True(t, errors.Is(err, apperror.ErrUnauthorized))
}
