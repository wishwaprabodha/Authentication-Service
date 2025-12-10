package controllers

import (
	"context"
	"net/http"

	"errors"

	"github.com/gin-gonic/gin"
	"github.com/wishwaprabodha/AuthenticationService/internal/api/middleware"
	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
	"github.com/wishwaprabodha/AuthenticationService/internal/dto/request"
	"github.com/wishwaprabodha/AuthenticationService/internal/dto/response"
	serviceError "github.com/wishwaprabodha/AuthenticationService/internal/errors"
	"github.com/wishwaprabodha/AuthenticationService/internal/services"
	http2 "github.com/wishwaprabodha/AuthenticationService/internal/utils/http"
	"go.opentelemetry.io/otel/trace"

	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel"
)

type AuthController struct {
	authService services.IAuthService
	ssoService  services.ISSOService
	cfg         *config.AppConfig
}

var tracer trace.Tracer

func NewAuthController(authService services.IAuthService, ssoService services.ISSOService, cfg *config.AppConfig) *AuthController {
	tracer = otel.Tracer("controllers:AuthController")
	return &AuthController{
		authService: authService,
		ssoService:  ssoService,
		cfg:         cfg,
	}
}

// Register handles user registration
func (h *AuthController) Register(c *gin.Context) {
	_, span := tracer.Start(context.Background(), "Register")
	defer span.End()
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	user, err := h.authService.Register(req.Email, req.Password, req.FirstName, req.LastName, req.Role)
	if err != nil {
		if errors.Is(err, serviceError.ErrUserAlreadyExists) {
			c.JSON(http.StatusConflict, http2.NewErrorResponse(err, "User already exists"))
			return
		}
		log.Error().Err(err).Msg("Failed to register user")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Failed to Register User"))
		return
	}

	// Respond
	resp := response.AuthResponse{
		User: user.SanitizedUser(),
	}
	c.JSON(http.StatusCreated, http2.NewSuccessResponse(resp, "User registered successfully"))
}

// Login handles user login
func (h *AuthController) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()

	token, user, err := h.authService.Login(req.Email, req.Password, ipAddress, userAgent, constants.PASSWORD_LOGIN)
	if err != nil {
		if errors.Is(err, serviceError.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(err, "Invalid credentials"))
			return
		}
		if errors.Is(err, serviceError.ErrAccountLocked) {
			c.JSON(http.StatusLocked, http2.NewErrorResponse(err, "Account locked"))
			return
		}
		if errors.Is(err, serviceError.ErrAccountDeactivated) {
			c.JSON(http.StatusForbidden, http2.NewErrorResponse(err, "Account deactivated"))
			return
		}
		log.Error().Err(err).Msg("Failed to log in user")
		c.JSON(http.StatusBadGateway, http2.NewErrorResponse(err, "Failed to login user"))
		return
	}

	resp := response.AuthResponse{
		Token: token,
		User:  user.SanitizedUser(),
	}
	c.JSON(http.StatusOK, http2.NewSuccessResponse(resp, "User logged in successfully"))
}

// LoginWithGoogle handles user login with Google
func (h *AuthController) LoginWithGoogle(c *gin.Context) {
	/*
		1. Generate State
		2. Get AuthUrl
		3. Redirect to Callback
	*/

	// Skipping Generating State Token
	state, stateErr := h.ssoService.GenerateStateToken()
	if stateErr != nil {
		log.Error().Err(stateErr).Msg("State Generation Error")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(stateErr, "State generation error"))
		return
	}

	authUrl, getAuthUrlErr := h.ssoService.GetAuthURL(constants.PROVIDER_GOOGLE, state)
	if getAuthUrlErr != nil {
		log.Error().Err(stateErr).Msg("AuthUrl Error")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(stateErr, "AuthUrl generation error"))
		return
	}
	c.Redirect(http.StatusTemporaryRedirect, authUrl)
}

func (h *AuthController) GoogleCallback(c *gin.Context) {
	/*
			1. Validate State
			2. Get AuthCode + Handle Errors
			3. Exchange Code for User Info - Handle Callback
		    4. Process Login with FRONTEND Redirection - Not to just return token
	*/
	state := c.Query("state")
	if stateErr := h.ssoService.ValidateStateToken(state); stateErr != nil {
		log.Error().Err(stateErr).Msg("AuthUrl Error")
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.SSOConfig.FrontendURL+"/login?error=invalid_state")
		return
	}
	code := c.Query("code")
	if code == "" {
		log.Error().Msg("AuthCode Missing")
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.SSOConfig.FrontendURL+"/login?error=missing_code")
		return
	}
	userInfo, getUserInfoErr := h.ssoService.HandleCallback(c.Request.Context(), constants.PROVIDER_GOOGLE, code)
	if getUserInfoErr != nil {
		log.Error().Err(getUserInfoErr).Msg("Callback Failed")
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.SSOConfig.FrontendURL+"/login?error=callback_failed")
		return
	}
	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()
	token, user, userErr := h.ssoService.ProcessSSOLogin(userInfo, ipAddress, userAgent)
	if userErr != nil {
		log.Error().Err(userErr).Msg("Failed to process SSO login")
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.SSOConfig.FrontendURL+"/login?error=login_failed")
		return
	}
	log.Info().Str("email", user.Email).Str("provider", string(constants.PROVIDER_GOOGLE)).Msg("SSO login successful")
	redirectURL := h.cfg.SSOConfig.FrontendURL + "/?token=" + token
	c.Redirect(http.StatusTemporaryRedirect, redirectURL)
}

func (h *AuthController) GetProfile(c *gin.Context) {
	// Get user ID from context
	email, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(nil, "Unauthorized"))
		return
	}

	user, err := h.authService.GetUserByEmail(email)
	if err != nil {
		log.Error().Err(err).Str("user_email", email).Msg("Failed to get user")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Failed to Get User"))
		return
	}

	resp := response.MeResponse{
		User: user.SanitizedUser(),
	}
	c.JSON(http.StatusOK, http2.NewSuccessResponse(resp, "User retrieved successfully"))
}

func (h *AuthController) ActivateAccount(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		log.Error().Msg("Activation token is required")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(nil, "Activation token is required"))
		return
	}
	email := c.Query("email")
	if email == "" {
		log.Error().Msg("Email is required for account activation")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(nil, "Email is required for account activation"))
		return
	}
	err := h.authService.ActivateAccount(email, token)
	if err != nil {
		log.Error().Err(err).Msg("Failed to activate account")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Failed to Activate Account"))
		return
	}

	// Redirect to login page
	redirectURL := h.cfg.FrontendHost + "/login"
	c.Redirect(http.StatusSeeOther, redirectURL)
}

// ForgotPassword handles forgot password requests
func (h *AuthController) ForgotPassword(c *gin.Context) {
	var req request.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()

	if err := h.authService.ForgotPassword(req.Email, ipAddress, userAgent); err != nil {
		log.Error().Err(err).Msg("Failed to process forgot password request")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to process request"))
		return
	}

	c.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "If the email exists, a password reset link has been sent"))
}

// ResetPassword handles password reset with token
func (h *AuthController) ResetPassword(c *gin.Context) {
	var req request.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()

	if err := h.authService.ResetPassword(req.Token, req.NewPassword, ipAddress, userAgent); err != nil {
		if errors.Is(err, serviceError.ErrInvalidToken) ||
			errors.Is(err, serviceError.ErrPasswordResetTokenExpired) ||
			errors.Is(err, serviceError.ErrPasswordResetTokenUsed) {
			c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid or expired token"))
			return
		}
		log.Error().Err(err).Msg("Failed to reset password")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to reset password"))
		return
	}

	c.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "Password reset successfully"))
}

// ChangePassword handles password change for authenticated users
func (h *AuthController) ChangePassword(c *gin.Context) {
	userID, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(nil, "Unauthorized"))
		return
	}

	var req request.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()

	if err := h.authService.ChangePassword(userID, req.OldPassword, req.NewPassword, ipAddress, userAgent); err != nil {
		if errors.Is(err, serviceError.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(err, "Invalid credentials"))
			return
		}
		if errors.Is(err, serviceError.ErrSamePassword) {
			c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid password"))
			return
		}
		log.Error().Err(err).Msg("Failed to change password")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to change password"))
		return
	}

	c.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "Password changed successfully"))
}

// UpdateProfile handles profile updates
func (h *AuthController) UpdateProfile(c *gin.Context) {
	userID, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(nil, "Unauthorized"))
		return
	}

	var req request.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	user, err := h.authService.UpdateProfile(userID, req.FirstName, req.LastName)
	if err != nil {
		log.Error().Err(err).Msg("Failed to update profile")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to update profile"))
		return
	}

	resp := response.MeResponse{
		User: user.SanitizedUser(),
	}
	c.JSON(http.StatusOK, http2.NewSuccessResponse(resp, "Profile updated successfully"))
}

// DeactivateAccount handles account deactivation
func (h *AuthController) DeactivateAccount(c *gin.Context) {
	userID, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(nil, "Unauthorized"))
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()

	if err := h.authService.DeactivateAccount(userID, ipAddress, userAgent); err != nil {
		log.Error().Err(err).Msg("Failed to deactivate account")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to deactivate account"))
		return
	}

	c.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "Account deactivated successfully"))
}

// DeleteAccount handles account deletion
func (h *AuthController) DeleteAccount(c *gin.Context) {
	userID, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(nil, "Unauthorized"))
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.Request.UserAgent()

	if err := h.authService.DeleteAccount(userID, ipAddress, userAgent); err != nil {
		log.Error().Err(err).Msg("Failed to delete account")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to delete account"))
		return
	}

	c.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "Account deleted successfully"))
}

// RequestEmailChange handles email change requests
func (h *AuthController) RequestEmailChange(c *gin.Context) {
	userID, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(nil, "Unauthorized"))
		return
	}

	var req request.ChangeEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	if err := h.authService.RequestEmailChange(userID, req.NewEmail, req.Password); err != nil {
		if errors.Is(err, serviceError.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(nil, "Invalid credentials"))
			return
		}
		if errors.Is(err, serviceError.ErrEmailAlreadyExists) {
			c.JSON(http.StatusConflict, http2.NewErrorResponse(err, "Email already exists"))
			return
		}
		log.Error().Err(err).Msg("Failed to request email change")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to request email change"))
		return
	}

	c.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "Verification email sent to new address"))
}

// ConfirmEmailChange handles email change confirmation
func (h *AuthController) ConfirmEmailChange(c *gin.Context) {
	var req request.ConfirmEmailChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Failed to parse request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid request"))
		return
	}

	if err := http2.ValidateRequestBody(req); err != nil {
		log.Error().Err(err).Msg("Invalid request body")
		c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Validation error"))
		return
	}

	if err := h.authService.ConfirmEmailChange(req.Token); err != nil {
		if errors.Is(err, serviceError.ErrInvalidToken) {
			c.JSON(http.StatusBadRequest, http2.NewErrorResponse(err, "Invalid token"))
			return
		}
		log.Error().Err(err).Msg("Failed to confirm email change")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to confirm email change"))
		return
	}

	c.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "Email changed successfully"))
}

// GetAccountActivity retrieves user account activity logs
func (h *AuthController) GetAccountActivity(c *gin.Context) {
	userID, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(nil, "Unauthorized"))
		return
	}

	logs, err := h.authService.GetAccountActivity(userID, 50) // Limit to last 50 activities
	if err != nil {
		log.Error().Err(err).Msg("Failed to retrieve account activity")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to retrieve activity"))
		return
	}

	c.JSON(http.StatusOK, http2.NewSuccessResponse(map[string]interface{}{
		"activities": logs,
	}, "Account activity retrieved successfully"))
}

// Logout handles user logout
func (h *AuthController) Logout(c *gin.Context) {
	userID, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, http2.NewErrorResponse(nil, "Unauthorized"))
		return
	}

	if err := h.authService.Logout(userID); err != nil {
		log.Error().Err(err).Msg("Failed to logout")
		c.JSON(http.StatusInternalServerError, http2.NewErrorResponse(err, "Failed to logout"))
		return
	}

	c.JSON(http.StatusOK, http2.NewSuccessResponse(nil, "Logged out successfully"))
}
