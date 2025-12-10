package controllers

import (
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
	"github.com/wishwaprabodha/AuthenticationService/internal/dto/response"
	"github.com/wishwaprabodha/AuthenticationService/internal/services"
	utilhttp "github.com/wishwaprabodha/AuthenticationService/internal/utils/http"
)

// HealthController handles health check requests
type HealthController struct {
	HealthService services.IHealthService
	Version       string
}

// NewHealthController creates a new health handler
func NewHealthController(healthService services.IHealthService, Version string) *HealthController {
	return &HealthController{
		HealthService: healthService,
		Version:       Version,
	}
}

// HealthCheck handles health check requests
func (h *HealthController) HealthCheck(c *gin.Context) {
	// Ping Mongo
	pingMongoErr := h.HealthService.PingMongoDB()
	if pingMongoErr != nil {
		c.JSON(http.StatusBadRequest, utilhttp.NewErrorResponse(pingMongoErr, "Health check failed for MongoDB"))
		return
	}

	// Ping Redis
	pingRedisErr := h.HealthService.PingRedis()
	if pingRedisErr != nil {
		c.JSON(http.StatusBadRequest, utilhttp.NewErrorResponse(pingRedisErr, "Health check failed for Redis"))
		return
	}

	//ping Queue
	pingQueueErr := h.HealthService.PingQueue()
	if pingQueueErr != nil {
		c.JSON(http.StatusBadRequest, utilhttp.NewErrorResponse(pingQueueErr, "Health check failed for Queue"))
		return
	}

	// Build health response
	health := response.HealthResponse{
		Status:  "ok",
		Version: h.Version,
		Details: map[string]string{
			"go_version": runtime.Version(),
			"os":         runtime.GOOS,
			"arch":       runtime.GOARCH,
		},
	}

	//
	// Respond
	c.JSON(http.StatusOK, utilhttp.NewSuccessResponse(health, "Health check completed"))
}
