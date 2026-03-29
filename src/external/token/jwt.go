package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Service implements port.TokenService using JWT.
type Service struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

type accessClaims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

type refreshClaims struct {
	TokenID string `json:"token_id"`
	jwt.RegisteredClaims
}

// New creates a new JWT token service.
func New(accessSecret, refreshSecret string, accessTTLMinutes, refreshTTLDays int) *Service {
	return &Service{
		accessSecret:  []byte(accessSecret),
		refreshSecret: []byte(refreshSecret),
		accessTTL:     time.Duration(accessTTLMinutes) * time.Minute,
		refreshTTL:    time.Duration(refreshTTLDays) * 24 * time.Hour,
	}
}

// GenerateAccessToken creates a signed access JWT.
func (s *Service) GenerateAccessToken(userID, email string) (string, error) {
	claims := accessClaims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.accessSecret)
}

// GenerateRefreshToken creates a signed refresh JWT and returns (token, tokenID, error).
func (s *Service) GenerateRefreshToken(userID string) (string, string, error) {
	tokenID := uuid.New().String()
	claims := refreshClaims{
		TokenID: tokenID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.refreshTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(s.refreshSecret)
	return signed, tokenID, err
}

// ValidateAccessToken parses and validates an access token.
func (s *Service) ValidateAccessToken(tokenStr string) (string, string, error) {
	t, err := jwt.ParseWithClaims(tokenStr, &accessClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.accessSecret, nil
	})
	if err != nil {
		return "", "", errors.New("invalid access token")
	}
	claims, ok := t.Claims.(*accessClaims)
	if !ok || !t.Valid {
		return "", "", errors.New("invalid access token claims")
	}
	return claims.Subject, claims.Email, nil
}

// ValidateRefreshToken parses and validates a refresh token.
func (s *Service) ValidateRefreshToken(tokenStr string) (string, string, error) {
	t, err := jwt.ParseWithClaims(tokenStr, &refreshClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.refreshSecret, nil
	})
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}
	claims, ok := t.Claims.(*refreshClaims)
	if !ok || !t.Valid {
		return "", "", errors.New("invalid refresh token claims")
	}
	return claims.Subject, claims.TokenID, nil
}
