package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
)

// LoggingMiddleware logs request information
func LoggingMiddleware(c *gin.Context) {
	logger := logger.NewLogger()
	start := time.Now()

	// Process request
	c.Next()

	// Log the request completion
	logger.Info("Request processed", map[string]interface{}{
		"request_id":  c.Writer.Header().Get("X-Request-ID"),
		"method":      c.Request.Method,
		"path":        c.Request.URL.Path,
		"remote_addr": c.ClientIP(),
		"status":      c.Writer.Status(),
		"bytes":       c.Writer.Size(),
		"elapsed_ms":  time.Since(start),
	})
}
