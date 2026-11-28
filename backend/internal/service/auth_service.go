package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"skyshare/internal/auth"
)

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type AuthService struct {
	refreshRepo RefreshTokenRepository
	jwtManager  *auth.JWTManager
	refreshTTL  time.Duration
}

func NewAuthService(
	refreshRepo RefreshTokenRepository,
	jwtManager *auth.JWTManager,
	refreshTTL time.Duration,
) (*AuthService, error) {
	if refreshRepo == nil {
		return nil, errors.New("refresh token repository is required")
	}

	if jwtManager == nil {
		return nil, errors.New("JWT manager is required")
	}

	if refreshTTL <= 0 {
		return nil, errors.New("refresh token TTL must be positive")
	}

	return &AuthService{
		refreshRepo: refreshRepo,
		jwtManager:  jwtManager,
		refreshTTL:  refreshTTL,
	}, nil
}

// IssueTokens issues an access token and an initial refresh token.
// Call this only after the user has been authenticated.
func (s *AuthService) IssueTokens(
	ctx context.Context,
	userID string,
) (*TokenPair, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, errors.New("user ID is required")
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	tokenHash, err := auth.HashRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to hash refresh token: %w", err)
	}

	tokenID := uuid.NewString()
	familyID := uuid.NewString()

	err = s.refreshRepo.Create(
		ctx,
		tokenID,
		userID,
		familyID,
		tokenHash,
		time.Now().Add(s.refreshTTL),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// Refresh rotates the refresh token and issues a new access token.
func (s *AuthService) Refresh(
	ctx context.Context,
	rawRefreshToken string,
) (*TokenPair, error) {
	oldHash, err := auth.HashRefreshToken(rawRefreshToken)
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	newHash, err := auth.HashRefreshToken(newRefreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to hash refresh token: %w", err)
	}

	newTokenID := uuid.NewString()

	userID, err := s.refreshRepo.Rotate(
		ctx,
		oldHash,
		newTokenID,
		newHash,
		time.Now().Add(s.refreshTTL),
	)
	if err != nil {
		return nil, err
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// Logout revokes the refresh token family.
func (s *AuthService) Logout(
	ctx context.Context,
	rawRefreshToken string,
) error {
	tokenHash, err := auth.HashRefreshToken(rawRefreshToken)
	if err != nil {
		return err
	}

	return s.refreshRepo.Revoke(ctx, tokenHash)
}
