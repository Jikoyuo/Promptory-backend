// Package middleware provides HTTP middleware for the StockWise API.
//
// WHY: Multi-tenant data isolation is critical for security. Every database
// query must be scoped to the organization. This middleware ensures org_id
// is always available in the request context.

package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Context key for organization ID.
// WHY: Using a typed key prevents collisions with other context values.
type contextKeyOrgID struct{}

// contextKeyUserRole struct{}
type contextKeyUserRole struct{}

// contextKeyOrgPlan struct{}
type contextKeyOrgPlan struct{}

// ContextWithOrg returns a new context with the organization ID stored.
func ContextWithOrg(ctx context.Context, orgID string) context.Context {
	return context.WithValue(ctx, contextKeyOrgID{}, orgID)
}

// GetOrgID extracts the organization ID from context.
// Returns empty string if not present.
func GetOrgIDFromContext(ctx context.Context) string {
	if orgID, ok := ctx.Value(contextKeyOrgID{}).(string); ok {
		return orgID
	}
	return ""
}

// ContextWithRole returns a new context with the user role stored.
func ContextWithRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, contextKeyUserRole{}, role)
}

// GetRoleFromContext extracts the user role from context.
func GetRoleFromContext(ctx context.Context) string {
	if role, ok := ctx.Value(contextKeyUserRole{}).(string); ok {
		return role
	}
	return ""
}

// OrganizationScope holds organization context for data queries.
// WHY: Packaging org context in a struct makes it easy to pass around
// and prevents typos when building queries.
type OrganizationScope struct {
	OrgID string
	Role  string
}

// NewOrganizationScope creates a new organization scope from the request.
// It extracts org_id and role from the Gin context (set by auth middleware).
func NewOrganizationScope(c *gin.Context) *OrganizationScope {
	return &OrganizationScope{
		OrgID: GetOrgIDFromGin(c),
		Role:  GetRoleFromGin(c),
	}
}

// GetOrgIDFromGin extracts org_id from Gin context.
func GetOrgIDFromGin(c *gin.Context) string {
	if orgID, exists := c.Get(ContextKeyOrgID); exists {
		return orgID.(string)
	}
	return ""
}

// GetRoleFromGin extracts role from Gin context.
func GetRoleFromGin(c *gin.Context) string {
	if role, exists := c.Get(ContextKeyRole); exists {
		return role.(string)
	}
	return ""
}

// RequireRole creates middleware that checks if the user has one of the allowed roles.
// WHY: Role-based access control prevents unauthorized actions. This middleware
// enforces role requirements at the routing level.
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetRoleFromGin(c)
		if role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "role not found in context",
			})
			return
		}

		for _, allowed := range allowedRoles {
			if role == allowed {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error":   "forbidden",
			"message": "insufficient permissions for this action",
			"code":    "INSUFFICIENT_ROLE",
		})
	}
}

// OrgMiddleware ensures organization context is injected into every request.
// WHY: This middleware runs after auth and guarantees that org_id is available.
// It also provides helper functions for building scoped queries.
func OrgMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		orgID := GetOrgIDFromGin(c)

		if orgID == "" {
			// Skip for unauthenticated routes (health checks, etc.)
			c.Next()
			return
		}

		// Inject org context into request context for downstream use
		ctx := ContextWithOrg(c.Request.Context(), orgID)
		role := GetRoleFromGin(c)
		ctx = ContextWithRole(ctx, role)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// BuildOrgFilter creates a SQL WHERE clause for org_id filtering.
// WHY: Multi-tenant data isolation requires every query to filter by org_id.
// This helper ensures consistent filter application across the codebase.
//
// Example: "org_id = $1" returns ["<org_id>"]
func (s *OrganizationScope) BuildOrgFilter() (clause string, args []interface{}) {
	return "org_id = $1", []interface{}{s.OrgID}
}

// BuildOrgFilterWithColumn returns a filter for a custom column name.
func (s *OrganizationScope) BuildOrgFilterWithColumn(column string) (clause string, args []interface{}) {
	return column + " = $1", []interface{}{s.OrgID}
}

// IsOwnerOrAdmin returns true if the user has owner or admin role.
// WHY: Certain operations (e.g., deleting organization, managing billing)
// should only be accessible to owners and admins.
func (s *OrganizationScope) IsOwnerOrAdmin() bool {
	return s.Role == "owner" || s.Role == "admin"
}

// IsStaffOrAbove returns true if the user has staff, admin, or owner role.
// WHY: Staff can perform most operations but cannot change billing or delete org.
func (s *OrganizationScope) IsStaffOrAbove() bool {
	return s.Role == "owner" || s.Role == "admin" || s.Role == "staff"
}