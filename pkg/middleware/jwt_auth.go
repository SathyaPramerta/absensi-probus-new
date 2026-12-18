package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/probus/absensi-probus-v2/pkg/response"
	"github.com/probus/absensi-probus-v2/pkg/utils"
)

const (
	ContextUserID   = "user_id"
	ContextEmail    = "user_email"
	ContextName     = "user_name"
	ContextRole     = "role"
	ContextIsLeader = "is_leader"
	ContextClaims   = "jwt_claims"
)

// JWTAuth validates bearer JWT tokens and populates identity fields in gin.Context.
func JWTAuth(tokenService *utils.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "Missing Authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Unauthorized(c, "Invalid Authorization header format. Expected 'Bearer <token>'")
			c.Abort()
			return
		}

		claims, err := tokenService.ValidateToken(parts[1])
		if err != nil {
			response.Unauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextEmail, claims.Email)
		c.Set(ContextName, claims.Name)
		c.Set(ContextRole, claims.Role)
		c.Set(ContextIsLeader, claims.IsLeader)
		c.Set(ContextClaims, claims)

		c.Next()
	}
}

// RequireRole checks whether the authenticated user has one of the allowed roles ("staff" or "admin").
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool)
	for _, r := range roles {
		allowed[strings.ToLower(r)] = true
	}

	return func(c *gin.Context) {
		roleVal, exists := c.Get(ContextRole)
		if !exists {
			response.Forbidden(c, "User role not identified")
			c.Abort()
			return
		}

		userRole, ok := roleVal.(string)
		if !ok || !allowed[strings.ToLower(userRole)] {
			response.Forbidden(c, "Anda tidak memiliki izin untuk mengakses resource ini.")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireLeader ensures the authenticated staff member holds a leader position.
func RequireLeader() gin.HandlerFunc {
	return func(c *gin.Context) {
		isLeader, _ := c.Get(ContextIsLeader)
		leaderFlag, ok := isLeader.(bool)
		if !ok || !leaderFlag {
			response.Forbidden(c, "Akses khusus Leader / Atasan.")
			c.Abort()
			return
		}
		c.Next()
	}
}

// ActiveUserChecker checks whether a staff user is currently active.
type ActiveUserChecker func(ctx context.Context, userID uint) (bool, error)

// RequireActiveUser ensures staff accounts deactivated in the DB are blocked even with an existing JWT.
func RequireActiveUser(checker ActiveUserChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString(ContextRole)
		if role != "staff" {
			c.Next()
			return
		}

		userID := c.GetUint(ContextUserID)
		active, err := checker(c.Request.Context(), userID)
		if err != nil {
			response.InternalError(c, "Gagal memverifikasi status akun", nil)
			c.Abort()
			return
		}
		if !active {
			response.Forbidden(c, "Akun Anda telah dinonaktifkan. Silakan hubungi administrator.")
			c.Abort()
			return
		}

		c.Next()
	}
}
