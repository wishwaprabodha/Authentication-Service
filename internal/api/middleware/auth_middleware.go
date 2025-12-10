package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/wishwaprabodha/AuthenticationService/internal/services"
	utilhttp "github.com/wishwaprabodha/AuthenticationService/internal/utils/http"
)

// UserIDKey is the context key for the user ID
const UserIDKey = "userID"

// AuthMiddleware authenticates requests
func AuthMiddleware(authService services.IAuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from the header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, utilhttp.NewErrorResponse(nil, "No authorization header"))
			c.Abort()
			return
		}

		// Parse token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, utilhttp.NewErrorResponse(nil, "Invalid authorization header format"))
			c.Abort()
			return
		}

		// Validate token
		token := parts[1]
		userID, err := authService.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, utilhttp.NewErrorResponse(err, "Unauthorized"))
			c.Abort()
			return
		}

		// Set user ID in context
		c.Set(UserIDKey, userID)

		// Process request
		c.Next()
	}
}

// GetUserIDFromContext gets the user ID from the context
func GetUserIDFromContext(c *gin.Context) (string, bool) {
	id, exists := c.Get(UserIDKey)
	if !exists {
		return "", false
	}
	str, ok := id.(string)
	return str, ok
}
