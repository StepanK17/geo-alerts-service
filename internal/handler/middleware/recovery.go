package middleware

import (
	"log"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/StepanK17/geo-alerts-service/internal/handler/response"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf(
					"[%s] panic recovered: %v\n%s",
					GetRequestID(c),
					err,
					debug.Stack(),
				)
				response.InternalError(c, "internal server error")
				c.Abort()
			}
		}()

		c.Next()
	}
}
