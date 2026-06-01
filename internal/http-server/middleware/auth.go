package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"warehouse-worker-api/internal/http-server/handler/response"
	jwtpkg "warehouse-worker-api/pkg/jwt"
)

const (
	RoleAdmin    = "admin"
	RoleEmployee = "employee"
)

const claimsKey = "auth_claims"

func Auth(manager *jwtpkg.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("access_token")
		if err != nil || token == "" {
			header := c.GetHeader("Authorization")
			if strings.HasPrefix(header, "Bearer ") {
				token = strings.TrimPrefix(header, "Bearer ")
			}
		}
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Err("UNAUTHORIZED", "authorization token is required"))
			return
		}

		claims, err := manager.Parse(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Err("UNAUTHORIZED", "invalid authorization token"))
			return
		}

		c.Set(claimsKey, claims)
		c.Next()
	}
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := map[string]struct{}{}
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(c *gin.Context) {
		claims, ok := Claims(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Err("UNAUTHORIZED", "authorization token is required"))
			return
		}
		if _, ok := allowed[claims.Role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, response.Err("FORBIDDEN", "not enough permissions"))
			return
		}
		c.Next()
	}
}

func Claims(c *gin.Context) (*jwtpkg.Claims, bool) {
	value, ok := c.Get(claimsKey)
	if !ok {
		return nil, false
	}
	claims, ok := value.(*jwtpkg.Claims)
	return claims, ok
}

func IsAdmin(c *gin.Context) bool {
	claims, ok := Claims(c)
	return ok && claims.Role == RoleAdmin
}

func WorkerID(c *gin.Context) (uuid.UUID, bool) {
	claims, ok := Claims(c)
	if !ok || claims.WorkerID == nil {
		return uuid.Nil, false
	}
	return *claims.WorkerID, true
}
