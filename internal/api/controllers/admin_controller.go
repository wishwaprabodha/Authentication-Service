package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/wishwaprabodha/AuthenticationService/internal/services"
	http2 "github.com/wishwaprabodha/AuthenticationService/internal/utils/http"
)

type AdminController struct {
	adminService services.IAdminService
}

func NewAdminController(adminService services.IAdminService) *AdminController {
	return &AdminController{
		adminService: adminService,
	}
}

// GetStats returns dashboard statistics
func (c *AdminController) GetStats(ctx *gin.Context) {
	stats, err := c.adminService.GetStats()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get stats")
		ctx.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to get stats"))
		return
	}

	ctx.JSON(http.StatusOK, http2.NewSuccessResponse(stats, "Stats retrieved successfully"))
}

// ListUsers returns paginated list of users
func (c *AdminController) ListUsers(ctx *gin.Context) {
	// Parse query parameters
	pageStr := ctx.Query("page")
	limitStr := ctx.Query("limit")
	status := ctx.Query("status")
	search := ctx.Query("search")

	page := 1
	limit := 20

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	result, err := c.adminService.ListUsers(page, limit, status, search)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list users")
		ctx.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to list users"))
		return
	}

	ctx.JSON(http.StatusOK, http2.NewSuccessResponse(result, "Users retrieved successfully"))
}

// GetUser returns a single user by ID
func (c *AdminController) GetUser(ctx *gin.Context) {
	userID := ctx.Param("id")
	if userID == "" {
		ctx.JSON(http.StatusBadRequest, http2.NewErrorResponse(nil, "User ID is required"))
		return
	}

	user, err := c.adminService.GetUser(userID)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to get user")
		ctx.JSON(http.StatusNotFound, http2.NewErrorResponse(err, "User not found"))
		return
	}

	ctx.JSON(http.StatusOK, http2.NewSuccessResponse(map[string]interface{}{
		"user": user.SanitizedUser(),
	}, "User retrieved successfully"))
}

// UpdateUserStatus updates user status
func (c *AdminController) UpdateUserStatus(ctx *gin.Context) {
	userID := ctx.Param("id")
	if userID == "" {
		ctx.JSON(http.StatusBadRequest, http2.NewErrorResponse(nil, "User ID is required"))
		return
	}

	var req struct {
		Status string `json:"status" validate:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		ctx.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		ctx.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	if err := c.adminService.UpdateUserStatus(userID, req.Status); err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to update user status")
		ctx.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to update user status"))
		return
	}

	ctx.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "User status updated successfully"))
}

// DeleteUser deletes a user
func (c *AdminController) DeleteUser(ctx *gin.Context) {
	userID := ctx.Param("id")
	if userID == "" {
		ctx.JSON(http.StatusBadRequest, http2.NewErrorResponse(nil, "User ID is required"))
		return
	}

	if err := c.adminService.DeleteUser(userID); err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to delete user")
		ctx.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to delete user"))
		return
	}

	ctx.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "User deleted successfully"))
}

// GetUserAuditLogs returns audit logs for a user
func (c *AdminController) GetUserAuditLogs(ctx *gin.Context) {
	userID := ctx.Param("id")
	if userID == "" {
		ctx.JSON(http.StatusBadRequest, http2.NewErrorResponse(nil, "User ID is required"))
		return
	}

	limitStr := ctx.Query("limit")
	limit := 50

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	logs, err := c.adminService.GetUserAuditLogs(userID, limit)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to get user audit logs")
		ctx.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to get audit logs"))
		return
	}

	ctx.JSON(http.StatusOK, http2.NewSuccessResponse(map[string]interface{}{
		"logs": logs,
	}, "Audit logs retrieved successfully"))
}

// GetRoles returns all roles
func (c *AdminController) GetRoles(ctx *gin.Context) {
	roles, err := c.adminService.GetRoles()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get roles")
		ctx.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to get roles"))
		return
	}

	ctx.JSON(http.StatusOK, http2.NewSuccessResponse(map[string]interface{}{
		"roles": roles,
	}, "Roles retrieved successfully"))
}

// GetPermissions returns all permissions
func (c *AdminController) GetPermissions(ctx *gin.Context) {
	permissions, err := c.adminService.GetPermissions()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get permissions")
		ctx.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to get permissions"))
		return
	}

	ctx.JSON(http.StatusOK, http2.NewSuccessResponse(map[string]interface{}{
		"permissions": permissions,
	}, "Permissions retrieved successfully"))
}

// ResetUserPassword resets a user's password (admin operation)
func (c *AdminController) ResetUserPassword(ctx *gin.Context) {
	userID := ctx.Param("id")
	if userID == "" {
		ctx.JSON(http.StatusBadRequest, http2.NewErrorResponse(nil, "User ID is required"))
		return
	}

	var req struct {
		NewPassword string `json:"new_password" validate:"required,min=8"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		ctx.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		ctx.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	if err := c.adminService.ResetUserPassword(userID, req.NewPassword); err != nil {
		log.Error().Err(err).Str("user_id", userID).Msg("Failed to reset user password")
		ctx.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to reset password"))
		return
	}

	ctx.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "Password reset successfully"))
}
