package router

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/wishwaprabodha/AuthenticationService/internal/api/controllers"
	middleware2 "github.com/wishwaprabodha/AuthenticationService/internal/api/middleware"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"
	"github.com/wishwaprabodha/AuthenticationService/internal/services"
)

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := uuid.New().String()
		c.Writer.Header().Set("X-Request-ID", id)
		c.Next()
	}
}

// NewRouter creates a new Gin router
func NewRouter(
	authController *controllers.AuthController,
	adminController *controllers.AdminController,
	healthController *controllers.HealthController,
	authService services.IAuthService,
	redisConn db.IRedisConnection,
) *gin.Engine {
	r := gin.New()

	// Middleware
	r.Use(gin.Recovery())
	r.Use(RequestIDMiddleware())
	r.Use(middleware2.LoggingMiddleware)
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Requested-With"},
		ExposeHeaders:    []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300 * time.Second,
	}))

	// Routes
	r.GET("/health", healthController.HealthCheck)

	// Auth routes
	authGroup := r.Group("/api/v1/auth")
	{
		// Public routes with rate limiting
		authGroup.POST("/register", middleware2.RegisterRateLimiter(redisConn), authController.Register)
		authGroup.POST("/login", middleware2.LoginRateLimiter(redisConn), authController.Login)
		authGroup.GET("/verify", authController.ActivateAccount)

		// SSO
		authGroup.GET("/sso/login", authController.LoginWithGoogle)
		authGroup.GET("/sso/callback", authController.GoogleCallback)

		// Password management (public)
		authGroup.POST("/forgot-password", middleware2.PasswordResetRateLimiter(redisConn), authController.ForgotPassword)
		authGroup.POST("/reset-password", authController.ResetPassword)

		// Email change confirmation (public)
		authGroup.POST("/change-email/confirm", authController.ConfirmEmailChange)

		// Protected routes
		protected := authGroup.Group("")
		protected.Use(middleware2.AuthMiddleware(authService))
		{
			// Profile management
			protected.GET("/profile", authController.GetProfile)
			protected.PUT("/profile", authController.UpdateProfile)
			protected.GET("/profile/activity", authController.GetAccountActivity)

			// Password management (authenticated)
			protected.POST("/change-password", authController.ChangePassword)

			// Email management
			protected.POST("/change-email/request", authController.RequestEmailChange)

			// Account management
			protected.POST("/deactivate", authController.DeactivateAccount)
			protected.DELETE("/delete", authController.DeleteAccount)

			// Session management
			protected.POST("/logout", authController.Logout)
		}
	}

	// Admin routes
	adminGroup := r.Group("/api/v1/admin")
	{
		// Protected admin routes
		adminGroup.Use(middleware2.AuthMiddleware(authService))
		// TODO: Add role-based authorization middleware to check for admin role

		// Statistics
		adminGroup.GET("/stats", adminController.GetStats)

		// User management
		adminGroup.GET("/users", adminController.ListUsers)
		adminGroup.GET("/users/:id", adminController.GetUser)
		adminGroup.PUT("/users/:id/status", adminController.UpdateUserStatus)
		adminGroup.DELETE("/users/:id", adminController.DeleteUser)
		adminGroup.POST("/users/:id/reset-password", adminController.ResetUserPassword)

		// Audit logs
		adminGroup.GET("/users/:id/logs", adminController.GetUserAuditLogs)

		// Roles and permissions
		adminGroup.GET("/roles", adminController.GetRoles)
		adminGroup.GET("/permissions", adminController.GetPermissions)
	}

	return r
}
