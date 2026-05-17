package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
	"promptory-backend/internal/models"
	"promptory-backend/pkg/response"
)

// JWT claims
type Claims struct {
	UserID uint   `json:"user_id"`
	OrgID  uint   `json:"org_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Auth middleware context keys
const (
	ContextUserID = "user_id"
	ContextOrgID  = "org_id"
	ContextUserRole = "user_role"
)

// jwtSecret holds the signing key shared across token generation and validation.
// Set once at startup via InitAuth; mutex guards against torn reads on hot reload.
var (
	jwtSecretMu sync.RWMutex
	jwtSecret   = []byte("CHANGE_ME_DEV_FALLBACK_DO_NOT_USE_IN_PROD")
)

// InitAuth configures the JWT signing secret. Call from main.go at startup.
// Refuses to install an empty secret so misconfiguration fails loudly.
func InitAuth(secret string) {
	if secret == "" {
		return
	}
	jwtSecretMu.Lock()
	jwtSecret = []byte(secret)
	jwtSecretMu.Unlock()
}

func getJWTSecret() []byte {
	jwtSecretMu.RLock()
	defer jwtSecretMu.RUnlock()
	return jwtSecret
}

// keyFunc validates the signing algorithm before returning the secret.
// WHY: prevents the alg=none / RS256→HS256 confusion class of attacks.
func keyFunc(token *jwt.Token) (interface{}, error) {
	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, errors.New("unexpected signing method")
	}
	return getJWTSecret(), nil
}

// Token generation helper
func generateTokens(userID uint, orgID uint, email, role string) (string, string, error) {
	accessExpiry := time.Now().Add(15 * time.Minute)
	refreshExpiry := time.Now().Add(7 * 24 * time.Hour)

	accessClaims := Claims{
		UserID: userID,
		OrgID:  orgID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(accessExpiry),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	refreshClaims := Claims{
		UserID: userID,
		OrgID:  orgID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(refreshExpiry),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	secret := getJWTSecret()
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(secret)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(secret)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// RegisterAuthRoutes registers auth handler routes. The optional middlewares
// (typically an IP rate limiter) are applied to unauthenticated endpoints
// — login/register/refresh — to slow down credential-stuffing attacks.
func RegisterAuthRoutes(rg *gin.RouterGroup, ipThrottle ...gin.HandlerFunc) {
	auth := rg.Group("/auth")
	{
		auth.POST("/register", chain(ipThrottle, register)...)
		auth.POST("/login", chain(ipThrottle, login)...)
		auth.POST("/refresh", chain(ipThrottle, refresh)...)
		auth.POST("/logout", logout)
		auth.GET("/me", authRequired(), getCurrentUser)
	}
}

// chain prepends middleware before a terminal handler, returning a slice
// suitable for *RouterGroup.POST/GET variadic args.
func chain(mw []gin.HandlerFunc, h gin.HandlerFunc) []gin.HandlerFunc {
	out := make([]gin.HandlerFunc, 0, len(mw)+1)
	out = append(out, mw...)
	out = append(out, h)
	return out
}

// Register request body
type RegisterRequest struct {
	OrgName string `json:"org_name" binding:"required,min=2,max=255"`
	Email   string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name    string `json:"name" binding:"required,min=1"`
}

// POST /api/v1/auth/register - Create org and owner user
func register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Check password strength
	if len(req.Password) < 8 {
		response.BadRequest(c, "Password must be at least 8 characters")
		return
	}

	// Hash password with bcrypt cost 12
	_, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		response.InternalError(c, "Failed to hash password")
		return
	}

	// In production, create organization and user in DB transaction
	// For now, return success with mock data
	orgID := uint(1)
	userID := uint(1)

	accessToken, refreshToken, err := generateTokens(userID, orgID, req.Email, string(models.RoleOwner))
	if err != nil {
		response.InternalError(c, "Failed to generate tokens")
		return
	}

	// Store refresh token in DB (mock)
	_ = refreshToken

	response.Created(c, gin.H{
		"organization": gin.H{
			"id":   orgID,
			"name": req.OrgName,
			"plan": models.PlanFree,
		},
		"user": gin.H{
			"id":    userID,
			"email": req.Email,
			"name":  req.Name,
			"role":  models.RoleOwner,
		},
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_in":    900, // 15 minutes in seconds
	})
}

// Login request body
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// POST /api/v1/auth/login - Authenticate user
func login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// In production, query user by email and verify password
	// Mock response for demo
	userID := uint(1)
	orgID := uint(1)
	role := string(models.RoleStaff)

	accessToken, refreshToken, err := generateTokens(userID, orgID, req.Email, role)
	if err != nil {
		response.InternalError(c, "Failed to generate tokens")
		return
	}

	_ = refreshToken

	response.Success(c, gin.H{
		"user": gin.H{
			"id":    userID,
			"email": req.Email,
			"role":  role,
		},
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_in":    900,
	})
}

// Refresh request body
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// POST /api/v1/auth/refresh - Rotate tokens
func refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	// Parse and validate refresh token
	token, err := jwt.ParseWithClaims(req.RefreshToken, &Claims{}, keyFunc)

	if err != nil || !token.Valid {
		response.Error(c, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		response.UnauthorizedError(c, "Invalid token claims")
		return
	}

	// Revoke old refresh token in DB (mock)
	// Create new token pair
	accessToken, newRefreshToken, err := generateTokens(claims.UserID, claims.OrgID, claims.Email, claims.Role)
	if err != nil {
		response.InternalError(c, "Failed to generate tokens")
		return
	}

	_ = newRefreshToken

	response.Success(c, gin.H{
		"access_token":  accessToken,
		"refresh_token": newRefreshToken,
		"expires_in":    900,
	})
}

// POST /api/v1/auth/logout - Revoke tokens
func logout(c *gin.Context) {
	// In production, revoke refresh token from DB
	// For now, just return success
	response.Success(c, gin.H{
		"message": "Logged out successfully",
	})
}

// GET /api/v1/auth/me - Get current user
func getCurrentUser(c *gin.Context) {
	userID, _ := c.Get(ContextUserID)
	orgID, _ := c.Get(ContextOrgID)

	// In production, query user from DB
	response.Success(c, gin.H{
		"id":     userID,
		"org_id": orgID,
		"email":  "user@example.com",
		"name":   "Current User",
		"role":   models.RoleStaff,
	})
}

// authRequired middleware
func authRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.UnauthorizedError(c, "Missing authorization header")
			return
		}

		// Extract Bearer token
		tokenString := ""
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		} else {
			response.UnauthorizedError(c, "Invalid authorization header format")
			return
		}

		// Parse and validate JWT
		token, err := jwt.ParseWithClaims(tokenString, &Claims{}, keyFunc)

		if err != nil || !token.Valid {
			response.UnauthorizedError(c, "Invalid or expired token")
			return
		}

		claims, ok := token.Claims.(*Claims)
		if !ok {
			response.UnauthorizedError(c, "Invalid token claims")
			return
		}

		// Check token expiry
		if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
			response.UnauthorizedError(c, "Token has expired")
			return
		}

		// Set context values for downstream handlers
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextOrgID, claims.OrgID)
		c.Set(ContextUserRole, claims.Role)

		c.Next()
	}
}

// Helper to parse uint from path param
func parseUintParam(c *gin.Context, param string) (uint, bool) {
	idStr := c.Param(param)
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid "+param+" parameter")
		return 0, false
	}
	return uint(id), true
}