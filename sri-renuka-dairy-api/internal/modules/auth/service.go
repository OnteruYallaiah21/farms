package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/users"
	"sri-renuka-dairy-api/internal/platform/security"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

type TransactionRunner interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	repository Repository
	users      *users.Service
	tokens     *security.TokenManager
	audit      *audit.Service
	tx         TransactionRunner
	refreshTTL time.Duration
	accessTTL  time.Duration
}

func NewService(repository Repository, userService *users.Service, tokens *security.TokenManager, auditService *audit.Service, tx TransactionRunner, accessTTL, refreshTTL time.Duration) *Service {
	return &Service{
		repository: repository,
		users:      userService,
		tokens:     tokens,
		audit:      auditService,
		tx:         tx,
		refreshTTL: refreshTTL,
		accessTTL:  accessTTL,
	}
}

func (s *Service) Login(ctx context.Context, req LoginRequest, requestID string) (TokenResponse, error) {
	login := strings.TrimSpace(req.Email)
	if login == "" {
		login = strings.ToLower(strings.TrimSpace(req.Username))
	}
	if login == "" {
		return TokenResponse{}, apperrors.ErrInvalidCredentials
	}
	user, err := s.users.GetByLogin(ctx, login)
	if err != nil {
		return TokenResponse{}, apperrors.ErrInvalidCredentials
	}
	if user.Status != constants.StatusActive {
		return TokenResponse{}, apperrors.ErrAccountDisabled
	}
	ok, err := security.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		return TokenResponse{}, apperrors.ErrInvalidCredentials
	}
	return s.issueTokens(ctx, user, requestID, "login")
}

func (s *Service) Refresh(ctx context.Context, rawRefresh, requestID string) (TokenResponse, error) {
	stored, err := s.repository.GetRefreshTokenByHash(ctx, security.HashRefreshToken(rawRefresh))
	if err != nil {
		return TokenResponse{}, apperrors.ErrInvalidToken
	}
	if stored.RevokedAt != nil || time.Now().UTC().After(stored.ExpiresAt) {
		_ = s.repository.RevokeAllForUser(ctx, stored.UserID)
		return TokenResponse{}, apperrors.ErrInvalidToken
	}
	principal, err := s.users.LoadPrincipal(ctx, stored.UserID)
	if err != nil {
		return TokenResponse{}, apperrors.ErrInvalidToken
	}
	if principal.Status != constants.StatusActive {
		return TokenResponse{}, apperrors.ErrAccountDisabled
	}
	user, err := s.users.GetByUsername(ctx, principal.Username)
	if err != nil {
		return TokenResponse{}, err
	}

	var response TokenResponse
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		issued, err := s.issueTokens(ctx, user, requestID, "refresh")
		if err != nil {
			return err
		}
		response = issued
		newHash := security.HashRefreshToken(issued.RefreshToken)
		newStored, err := s.repository.GetRefreshTokenByHash(ctx, newHash)
		if err != nil {
			return err
		}
		return s.repository.RevokeRefreshToken(ctx, stored.ID, &newStored.ID)
	})
	if err != nil {
		return TokenResponse{}, err
	}
	return response, nil
}

func (s *Service) Logout(ctx context.Context, rawRefresh string) error {
	stored, err := s.repository.GetRefreshTokenByHash(ctx, security.HashRefreshToken(rawRefresh))
	if err != nil {
		return nil
	}
	return s.repository.RevokeRefreshToken(ctx, stored.ID, nil)
}

func (s *Service) ChangePassword(
	ctx context.Context,
	principal middleware.Principal,
	req ChangePasswordRequest,
	requestID string,
) (users.UserResponse, error) {
	user, err := s.users.ChangePassword(ctx, principal, req.CurrentPassword, req.NewPassword, requestID)
	if err != nil {
		return users.UserResponse{}, err
	}
	return users.ToResponse(user), nil
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (users.UserResponse, error) {
	principal, err := s.users.LoadPrincipal(ctx, userID)
	if err != nil {
		return users.UserResponse{}, err
	}
	user, err := s.users.Get(ctx, principal, userID)
	if err != nil {
		return users.UserResponse{}, err
	}
	return users.ToResponse(user), nil
}

func (s *Service) issueTokens(ctx context.Context, user users.User, requestID, action string) (TokenResponse, error) {
	access, expiresAt, err := s.tokens.IssueAccessToken(user.ID.String(), user.FarmID.String(), user.Username, user.Role)
	if err != nil {
		return TokenResponse{}, err
	}
	rawRefresh, err := randomToken()
	if err != nil {
		return TokenResponse{}, err
	}
	refresh := RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: security.HashRefreshToken(rawRefresh),
		ExpiresAt: time.Now().UTC().Add(s.refreshTTL),
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repository.InsertRefreshToken(ctx, refresh); err != nil {
		return TokenResponse{}, err
	}
	_ = s.audit.Record(ctx, audit.RecordInput{
		FarmID:       &user.FarmID,
		UserID:       &user.ID,
		Module:       "auth",
		Action:       action,
		ResourceType: "session",
		ResourceID:   &refresh.ID,
		RequestID:    requestID,
	})
	return TokenResponse{
		AccessToken:  access,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(expiresAt).Seconds()),
		User:         users.ToResponse(user),
	}, nil
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
