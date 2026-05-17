// Package middleware provides HTTP middleware for the StockWise API.
//
// WHY: Authentication is a cross-cutting concern that must be applied to all
// protected routes. Centralizing JWT validation here ensures consistent
// security enforcement without duplicating logic across handlers.

package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Context keys for storing JWT claims in request context.
// WHY: Using package-level constants prevents typos and allows centralized
// key management across the entire codebase.
const (
	ContextKeyUserID = "user_id"
	ContextKeyOrgID  = "org_id"
	ContextKeyRole   = "role"
)

// Claims represents the JWT token claims structure.
// WHY: Defining a custom claims type allows us to add our own fields
// (user_id, org_id, role) beyond the standard claims.
type Claims struct {
	UserID string `json:"user_id"`
	OrgID  string `json:"org_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// AuthConfig holds configuration for the auth middleware.
type AuthConfig struct {
	Secret          string // JWT signing secret
	AccessTokenTTL  int    // Access token TTL in minutes
	RefreshTokenTTL int    // Refresh token TTL in days
}

// authMiddleware is the JWT validation middleware.
type authMiddleware struct {
	config AuthConfig
}

// NewAuth creates a new auth middleware instance.
// WHY: Factory pattern allows dependency injection and makes testing easier.
func NewAuth(config AuthConfig) gin.HandlerFunc {
	m := &authMiddleware{config: config}
	return m.Handler()
}

// Handler returns the Gin handler function for JWT validation.
func (m *authMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		// WHY: Standard practice to pass JWT in Bearer token format
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "missing authorization header",
			})
			return
		}

		// Validate Bearer prefix
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid authorization header format",
			})
			return
		}

		tokenString := parts[1]

		// Parse and validate the token
		claims, err := m.validateToken(tokenString)
		if err != nil {
			m.handleTokenError(c, err)
			return
		}

		// Inject claims into context for downstream handlers
		// WHY: Storing claims in context allows handlers to access user info
		// without re-parsing the token
		ctx := contextWithClaims(c.Request.Context(), claims)
		c.Request = c.Request.WithContext(ctx)

		// Also set Gin context keys for convenience
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyOrgID, claims.OrgID)
		c.Set(ContextKeyRole, claims.Role)

		c.Next()
	}
}

// validateToken parses and validates a JWT token.
// WHY: Separating validation logic allows for easier testing and reuse.
func (m *authMiddleware) validateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		// WHY: Checking the signing method prevents algorithm confusion attacks
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(m.config.Secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}

	return claims, nil
}

// handleTokenError maps token validation errors to appropriate HTTP responses.
func (m *authMiddleware) handleTokenError(c *gin.Context, err error) {
	if errors.Is(err, ErrTokenExpired) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error":   "token_expired",
			"message": "access token has expired",
			"code":    "TOKEN_EXPIRED",
		})
		return
	}

	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"error":   "unauthorized",
		"message": "invalid or malformed token",
		"code":    "TOKEN_INVALID",
	})
}

// TokenRefresh handles token refresh requests.
// WHY: Token refresh is a separate concern that should be handled by a
// dedicated endpoint with refresh token rotation for security.
func TokenRefresh(config AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			RefreshToken string `json:"refresh_token" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "bad_request",
				"message": "refresh_token is required",
			})
			return
		}

		// Parse refresh token
		token, err := jwt.ParseWithClaims(req.RefreshToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			return []byte(config.Secret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid refresh token",
			})
			return
		}

		claims, ok := token.Claims.(*Claims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid token claims",
			})
			return
		}

		// Generate new access token
		accessToken, err := GenerateAccessToken(claims.UserID, claims.OrgID, claims.Role, config)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "internal_error",
				"message": "failed to generate access token",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"access_token": accessToken,
			"token_type":   "Bearer",
		})
	}
}

// GenerateAccessToken creates a new JWT access token.
// WHY: Exporting this function allows other packages (e.g., auth handlers)
// to generate tokens without duplicating the logic.
func GenerateAccessToken(userID, orgID, role string, config AuthConfig) (string, error) {
	now := time.Now()
	claims := &Claims{
		UserID: userID,
		OrgID:  orgID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(config.AccessTokenTTL) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.Secret))
}

// GenerateRefreshToken creates a new JWT refresh token.
// WHY: Refresh tokens have a longer TTL and are used to obtain new access tokens.
func GenerateRefreshToken(userID, orgID, role string, config AuthConfig) (string, error) {
	now := time.Now()
	claims := &Claims{
		UserID: userID,
		OrgID:  orgID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(config.RefreshTokenTTL) * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.Secret))
}

// contextWithClaims stores JWT claims in the request context.
func contextWithClaims(ctx context.Context, claims *Claims) context.Context {
	// Store all claims for complete context
	ctx = context.WithValue(ctx, ContextKeyUserID, claims.UserID)
	ctx = context.WithValue(ctx, ContextKeyOrgID, claims.OrgID)
	ctx = context.WithValue(ctx, ContextKeyRole, claims.Role)
	return ctx
}

// GetUserID extracts user_id from context.
func GetUserID(ctx context.Context) string {
	if userID, ok := ctx.Value(ContextKeyUserID).(string); ok {
		return userID
	}
	return ""
}

// GetOrgID extracts org_id from context.
func GetOrgID(ctx context.Context) string {
	if orgID, ok := ctx.Value(ContextKeyOrgID).(string); ok {
		return orgID
	}
	return ""
}

// GetRole extracts role from context.
func GetRole(ctx context.Context) string {
	if role, ok := ctx.Value(ContextKeyRole).(string); ok {
		return role
	}
	return ""
}

// Sentinel errors for token validation.
// WHY: Using sentinel errors allows callers to distinguish between different
// failure modes (expired vs invalid) for appropriate handling.
var (
	ErrTokenExpired = errors.New("token has expired")
	ErrTokenInvalid = errors.New("token is invalid")
)