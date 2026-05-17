//go:build wip
// +build wip

package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"promptory-backend/internal/errors"
	"promptory-backend/internal/models"
	"promptory-backend/internal/repository"
)

// AuthService handles authentication and authorization
type AuthService struct {
	userRepo        repository.UserRepository
	orgRepo         repository.OrganizationRepository
	refreshTokenRepo repository.RefreshTokenRepository
	jwtSecret       string
	bcryptCost      int
}

// NewAuthService creates a new auth service
func NewAuthService(
	userRepo repository.UserRepository,
	orgRepo repository.OrganizationRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	jwtSecret string,
) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		orgRepo:          orgRepo,
		refreshTokenRepo: refreshTokenRepo,
		jwtSecret:        jwtSecret,
		bcryptCost:       12,
	}
}

// RegisterOrganizationInput represents input for organization registration
type RegisterOrganizationInput struct {
	OrgName string
	AdminEmail string
	AdminPassword string
	AdminName string
}

// LoginInput represents login credentials
type LoginInput struct {
	Email    string
	Password string
}

// TokenResponse represents JWT token response
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// RegisterOrganization creates a new organization with owner user
func (s *AuthService) RegisterOrganization(ctx context.Context, input RegisterOrganizationInput) (*TokenResponse, error) {
	existingUser, err := s.userRepo.GetByEmail(ctx, input.AdminEmail)
	if err == nil && existingUser != nil {
		return nil, errors.NewDomainError("EMAIL_EXISTS", "email already registered")
	}

	org := &models.Organization{
		ID:               generateUUID(),
		Name:             input.OrgName,
		SubscriptionPlan: "free",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.orgRepo.Create(ctx, org); err != nil {
		return nil, fmt.Errorf("failed to create organization: %w", err)
	}

	// Check plan limits for free tier
	limits := models.PlanLimits["free"]
	userCount, err := s.userRepo.CountByOrg(ctx, org.ID)
	if err != nil || userCount >= limits["users"] {
		return nil, errors.NewLimitExceededError("users")
	}

	passwordHash, err := hashPassword(input.AdminPassword, s.bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		ID:           generateUUID(),
		OrgID:        org.ID,
		Email:        input.AdminEmail,
		PasswordHash: passwordHash,
		Role:         "owner",
		Name:         input.AdminName,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return s.generateTokens(ctx, user)
}

// Login authenticates a user and returns JWT tokens
func (s *AuthService) Login(ctx context.Context, input LoginInput) (*TokenResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, errors.ErrUnauthorized
	}

	if !verifyPassword(input.Password, user.PasswordHash) {
		return nil, errors.ErrUnauthorized
	}

	return s.generateTokens(ctx, user)
}

// RefreshToken refreshes the access token using refresh token
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	tokenHash := hashToken(refreshToken)

	storedToken, err := s.refreshTokenRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, errors.ErrUnauthorized
	}

	if storedToken.ExpiresAt.Before(time.Now()) {
		return nil, errors.NewDomainError("TOKEN_EXPIRED", "refresh token has expired")
	}

	user, err := s.userRepo.GetByID(ctx, storedToken.UserID)
	if err != nil {
		return nil, errors.ErrUnauthorized
	}

	if err := s.refreshTokenRepo.DeleteByUser(ctx, user.ID); err != nil {
		return nil, fmt.Errorf("failed to revoke old token: %w", err)
	}

	return s.generateTokens(ctx, user)
}

// Logout invalidates the refresh token
func (s *AuthService) Logout(ctx context.Context, userID string) error {
	if err := s.refreshTokenRepo.DeleteByUser(ctx, userID); err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}

	return nil
}

// generateTokens generates access and refresh tokens
func (s *AuthService) generateTokens(ctx context.Context, user *models.User) (*TokenResponse, error) {
	accessToken, err := generateJWT(user.ID, user.OrgID, user.Role, 15*time.Minute, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	tokenHash := hashToken(refreshToken)
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	refreshTokenRecord := &models.RefreshToken{
		ID:        generateUUID(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}

	if err := s.refreshTokenRepo.Create(ctx, refreshTokenRecord); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    900, // 15 minutes in seconds
		TokenType:    "Bearer",
	}, nil
}

// VerifyToken verifies a JWT token and returns claims
func (s *AuthService) VerifyToken(ctx context.Context, tokenString string) (*JWTClaims, error) {
	return verifyJWT(tokenString, s.jwtSecret)
}

// CreateAPIKey generates an API key for an organization
func (s *AuthService) CreateAPIKey(ctx context.Context, orgID string) (string, error) {
	org, err := s.orgRepo.GetByID(ctx, orgID)
	if err != nil {
		return "", errors.NewNotFoundError("organization")
	}

	apiKey := generateAPIKey()

	org.APIKey.String = apiKey
	org.APIKey.Valid = true

	if err := s.orgRepo.Update(ctx, org); err != nil {
		return "", fmt.Errorf("failed to update organization: %w", err)
	}

	return apiKey, nil
}

// JWTClaims represents JWT token claims
type JWTClaims struct {
	UserID string `json:"user_id"`
	OrgID  string `json:"org_id"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
	Iat    int64  `json:"iat"`
}

// hashToken creates a hash of a token for storage
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}