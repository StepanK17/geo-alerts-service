package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/StepanK17/geo-alerts-service/internal/handler/response"
)

const (
	authHeader   = "Authorization"
	apiKeyPrefix = "Bearer "
)

type AuthMiddleware struct {
	apiKey string
}

func NewAuthMiddleware(apiKey string) *AuthMiddleware {
	return &AuthMiddleware{apiKey: apiKey}
}

func (m *AuthMiddleware) Wrap(next gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader(authHeader)

		if auth == "" {
			response.Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}

		if !strings.HasPrefix(auth, apiKeyPrefix) {
			response.Unauthorized(c, "invalid authorization format, expected: Bearer <api-key>")
			c.Abort()
			return
		}

		key := strings.TrimPrefix(auth, apiKeyPrefix)

		if key != m.apiKey {
			response.Unauthorized(c, "invalid api key")
			c.Abort()
			return
		}

		next(c)
	}
}
