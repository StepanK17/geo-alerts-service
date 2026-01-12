package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func Logging() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		requestID := GetRequestID(c)
		statusCode := c.Writer.Status()

		log.Printf(
			"[%s] %s %s %d %s",
			requestID,
			c.Request.Method,
			c.Request.URL.Path,
			statusCode,
			time.Since(start),
		)
	}
}
