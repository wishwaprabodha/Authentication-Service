package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/rs/zerolog/log"
	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
	"github.com/wishwaprabodha/AuthenticationService/internal/dto/request"
	customErrors "github.com/wishwaprabodha/AuthenticationService/internal/errors"
	models2 "github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/queue"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"
	utils2 "github.com/wishwaprabodha/AuthenticationService/internal/utils"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/oauth2"
)

// AuthService is the implementation of the auth service
type AuthService struct {
	userRepo          repository.IUserRepository
	passwordResetRepo repository.IPasswordResetRepository
	auditLogRepo      repository.IAuditLogRepository
	roleRepo          repository.IRoleRepository
	userRoleRepo      repository.IUserRoleRepository
	redisConnection   db.IRedisConnection
	queueService      queue.IQueueConnection
	EmailService      IEmailService
	config            config.AppConfig
	Authenticator     request.AuthenticatorRequest
}

// NewAuthService creates a new auth service
func NewAuthService(
	userRepo repository.IUserRepository,
	passwordResetRepo repository.IPasswordResetRepository,
	auditLogRepo repository.IAuditLogRepository,
	roleRepo repository.IRoleRepository,
	userRoleRepo repository.IUserRoleRepository,
	redisConnection db.IRedisConnection,
	queueService queue.IQueueConnection,
	emailService IEmailService,
	config config.AppConfig,
	authenticator request.AuthenticatorRequest,
) IAuthService {

	provider, _ := oidc.NewProvider(
		context.Background(),
		"https://"+os.Getenv("AUTH0_DOMAIN")+"/",
	)

	googleConfig := oauth2.Config{
		ClientID:     os.Getenv("AUTH0_CLIENT_ID"),
		ClientSecret: os.Getenv("AUTH0_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("AUTH0_CALLBACK_URL"),
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile"},
	}

	googleAuthenticator := &request.AuthenticatorRequest{
		Provider: provider,
		Config:   googleConfig,
	}

	return &AuthService{
		userRepo:          userRepo,
		passwordResetRepo: passwordResetRepo,
		auditLogRepo:      auditLogRepo,
		roleRepo:          roleRepo,
		userRoleRepo:      userRoleRepo,
		redisConnection:   redisConnection,
		queueService:      queueService,
		EmailService:      emailService,
		config:            config,
		Authenticator:     *googleAuthenticator,
	}
}

type IAuthService interface {
	Register(email, password, firstName, lastName, role string) (*models2.User, error)
	Login(email, password, ipAddress, userAgent, loginType string) (string, *models2.User, error)
	GetUserByID(id string) (*models2.User, error)
	GetUserByEmail(email string) (*models2.User, error)
	ValidateToken(token string) (string, error)
	ActivateAccount(email, token string) error
	// Password management
	ForgotPassword(email, ipAddress, userAgent string) error
	ResetPassword(token, newPassword, ipAddress, userAgent string) error
	ChangePassword(userID, oldPassword, newPassword, ipAddress, userAgent string) error
	// Profile management
	UpdateProfile(userID, firstName, lastName string) (*models2.User, error)
	DeactivateAccount(userID, ipAddress, userAgent string) error
	DeleteAccount(userID, ipAddress, userAgent string) error
	// Email management
	RequestEmailChange(userID, newEmail, password string) error
	ConfirmEmailChange(token string) error
	// Audit logs
	GetAccountActivity(userID string, limit int) ([]models2.AuditLog, error)
	Logout(userID string) error
	SSOLogin(email, ipAddress, userAgent string) (*models2.User, error)
}

func (s *AuthService) Register(email, password, firstName, lastName, role string) (*models2.User, error) {
	if err := utils2.ValidateEmail(email); err != nil {
		return nil, err
	}
	if err := utils2.ValidatePassword(password); err != nil {
		return nil, err
	}
	existingUser, err := s.userRepo.FindByEmail(email)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, customErrors.ErrInvalidCredentials
	}
	if existingUser.Email == email {
		return nil, customErrors.ErrUserAlreadyExists
	}

	hashedPassword, err := utils2.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// Determine role: admin for specific email, user for others
	roleName := "user"
	if email == "wishwa.prabodha6eo112@gmail.com" {
		roleName = "admin"
	} else if role != "" {
		roleName = role
	}

	// Verify role exists
	roleRecord, roleErr := s.roleRepo.FindByName(roleName)
	if roleErr != nil {
		log.Error().Err(roleErr).Str("role", roleName).Msg("Role not found")
		return nil, fmt.Errorf("role '%s' not found in system", roleName)
	}

	user := models2.NewUser(email, hashedPassword, firstName, lastName, roleName)

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Create user-role mapping
	userRole := models2.NewUserRole(user.ID, roleRecord.ID)
	if err := s.userRoleRepo.Create(userRole); err != nil {
		log.Error().Err(err).Str("user_id", user.ID).Str("role_id", roleRecord.ID).Msg("Failed to create user-role mapping")
		// Continue even if user-role mapping fails
	}

	// Send Email Verification
	if err := s.SendVerificationEmail(email); err != nil {
		log.Error().Err(err).Str("email", email).Msg("Failed to send verification email")
		return nil, fmt.Errorf("failed to send verification email: %w", err)
	}
	return user, nil
}

func (s *AuthService) Login(email, password, ipAddress, userAgent, loginType string) (string, *models2.User, error) {
	user, findUserErr := s.userRepo.FindByEmail(email)
	if findUserErr != nil {
		if errors.Is(findUserErr, mongo.ErrNoDocuments) {
			// Log failed login attempt
			s.logAuditEvent("", models2.EventLoginFailed, ipAddress, userAgent, false, map[string]interface{}{
				"email":  email,
				"reason": "user not found",
			})
			return "", nil, customErrors.ErrInvalidCredentials
		}
		return "", nil, findUserErr
	}

	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		s.logAuditEvent(user.ID, models2.EventLoginFailed, ipAddress, userAgent, false, map[string]interface{}{
			"email":  email,
			"reason": "account locked",
		})
		return "", nil, customErrors.ErrAccountLocked
	}

	if user.Status == constants.ACCOUNT_DEACTIVATED || user.Status == constants.ACCOUNT_DELETED {
		s.logAuditEvent(user.ID, models2.EventLoginFailed, ipAddress, userAgent, false, map[string]interface{}{
			"email":  email,
			"reason": "account deactivated or deleted",
		})
		return "", nil, customErrors.ErrAccountDeactivated
	}

	if loginType == constants.PASSWORD_LOGIN {
		if !utils2.CheckPasswordHash(password, user.Password) {
			// Increment failed login attempts
			s.handleFailedLogin(&user, ipAddress, userAgent)
			return "", nil, customErrors.ErrInvalidCredentials
		}

		// Successful login - reset failed attempts if any
		if user.FailedLoginAttempts > 0 || user.LockedUntil != nil {
			s.userRepo.UpdateByEmail(map[string]interface{}{
				"failed_login_attempts": 0,
				"locked_until":          nil,
				"last_login_at":         time.Now(),
			}, email)
		}
	}

	// Get user role and permissions
	role, roleErr := s.roleRepo.FindByName(user.RoleName)
	if roleErr != nil {
		return "", nil, roleErr
	}

	token, tokenErr := utils2.GenerateToken(user.Email, s.config.JWT.Secret, role.Name, role.Permissions, s.config.JWT.Expiration, constants.EVENT_USER_LOGIN)
	if tokenErr != nil {
		return "", nil, tokenErr
	}

	if cacheErr := s.CacheToken(user.ID, token); cacheErr != nil {
		log.Error().Err(cacheErr).Str("user_id", user.ID).Msg("Failed to cache token")
	}

	// Log successful login
	s.logAuditEvent(user.ID, models2.EventLoginSuccess, ipAddress, userAgent, true, map[string]interface{}{
		"email": email,
	})

	return token, &user, nil
}

// GetUserByID gets a user by ID
func (s *AuthService) GetUserByID(id string) (*models2.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail gets a user by Email
func (s *AuthService) GetUserByEmail(email string) (*models2.User, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ValidateToken validates a JWT token
func (s *AuthService) ValidateToken(token string) (string, error) {
	// Validate JWT
	userID, err := utils2.ValidateToken(token, s.config.JWT.Secret, constants.EVENT_USER_LOGIN)
	if err != nil {
		return "", customErrors.ErrInvalidToken
	}

	// Check if token is in cache
	cachedToken, err := s.GetCachedToken(userID)
	if err == nil && cachedToken != token {
		return "", customErrors.ErrInvalidToken
	}

	return userID, nil
}

// CacheToken caches a token
func (s *AuthService) CacheToken(userID, token string) error {
	cacheKey := fmt.Sprintf("token:%s", userID)
	return s.redisConnection.Set(cacheKey, token, time.Duration(s.config.Redis.TTL))
}

// GetCachedToken gets a cached token
func (s *AuthService) GetCachedToken(userID string) (string, error) {
	cacheKey := fmt.Sprintf("token:%s", userID)
	return s.redisConnection.Get(cacheKey)
}

// PublishUserEvent publishes a user event
func (s *AuthService) PublishUserEvent(eventType string, userEvent models2.UserEvent) error {
	userDataBytes, marshalError := json.Marshal(userEvent)
	if marshalError != nil {
		log.Error().Err(marshalError).Str("user_id", userEvent.User.ID).Msg("Failed to marshal user data")
		return marshalError
	}

	err := s.queueService.Publish(s.config.RabbitMQ.Exchanges[0].Name, eventType, userDataBytes)
	if err != nil {
		log.Error().Err(err).Str("event_type", eventType).Str("user_id", userEvent.User.ID).Msg("Failed to publish user event")
		return err
	}
	log.Info().Str("event_type", eventType).Str("user_id", userEvent.User.ID).Msg("Published user event")
	return nil
}

// ActivateAccount activate an account after email verification
func (s *AuthService) ActivateAccount(email, token string) error {
	decodedToken, decodeErr := utils2.ValidateToken(token, s.config.JWT.Secret, constants.EVENT_USER_ACTIVATION)
	if decodeErr != nil {
		log.Error().Err(decodeErr).Str("token", token).Msg("Failed to decode token")
		return fmt.Errorf("failed to decode token: %w", decodeErr)
	}
	if decodedToken != email {
		log.Error().Str("token", token).Str("email", email).Msg("Token does not match email")
		return customErrors.ErrInvalidToken
	}
	// Update user status to active
	userModel := map[string]interface{}{
		"status": constants.ACCOUNT_ACTIVATED,
	}

	_, updateErr := s.userRepo.UpdateByEmail(userModel, email)
	if updateErr != nil {
		log.Error().Err(updateErr).Str("email", email).Msg("Failed to update user status")
		return fmt.Errorf("failed to update user status: %w", updateErr)
	}
	return nil
}

// handleFailedLogin increments failed login attempts and locks account if necessary
func (s *AuthService) handleFailedLogin(user *models2.User, ipAddress, userAgent string) {
	user.FailedLoginAttempts++

	updateData := map[string]interface{}{
		"failed_login_attempts": user.FailedLoginAttempts,
	}

	if user.FailedLoginAttempts >= constants.MAX_FAILED_LOGIN_ATTEMPTS {
		lockoutTime := time.Now().Add(time.Duration(constants.LOCKOUT_DURATION_MINUTES) * time.Minute)
		updateData["locked_until"] = lockoutTime
		updateData["status"] = constants.ACCOUNT_LOCKED

		// Log account locked event
		s.logAuditEvent(user.ID, models2.EventAccountLocked, ipAddress, userAgent, true, map[string]interface{}{
			"failed_attempts": user.FailedLoginAttempts,
			"locked_until":    lockoutTime,
		})
	}

	s.userRepo.UpdateByEmail(updateData, user.Email)

	// Log failed login
	s.logAuditEvent(user.ID, models2.EventLoginFailed, ipAddress, userAgent, false, map[string]interface{}{
		"email":    user.Email,
		"attempts": user.FailedLoginAttempts,
	})
}

// logAuditEvent logs an audit event
func (s *AuthService) logAuditEvent(userID, eventType, ipAddress, userAgent string, success bool, eventData map[string]interface{}) {
	auditLog := models2.NewAuditLog(userID, eventType, ipAddress, userAgent, success, eventData)
	if err := s.auditLogRepo.Create(auditLog); err != nil {
		log.Error().Err(err).Str("event_type", eventType).Msg("Failed to create audit log")
	}
}

// ForgotPassword initiates password reset process
func (s *AuthService) ForgotPassword(email, ipAddress, userAgent string) error {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			// Don't reveal if email exists or not for security
			return nil
		}
		return err
	}

	role, roleErr := s.roleRepo.FindByName(user.RoleName)
	if roleErr != nil {
		return roleErr
	}
	// Generate password reset token
	token, err := utils2.GenerateToken(user.Email, s.config.JWT.Secret, role.Name, role.Permissions,
		constants.PASSWORD_RESET_TOKEN_EXPIRY_MINUTES,
		constants.EVENT_PASSWORD_RESET)
	if err != nil {
		return fmt.Errorf("failed to generate password reset token: %w", err)
	}

	// Store token in database
	expiresAt := time.Now().Add(time.Duration(constants.PASSWORD_RESET_TOKEN_EXPIRY_MINUTES) * time.Minute)
	resetToken := models2.NewPasswordResetToken(user.ID, token, expiresAt)
	if err := s.passwordResetRepo.Create(resetToken); err != nil {
		return err
	}

	// Send password reset email
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.config.Host, token)
	emailContent := fmt.Sprintf(`
		<html>
		<body>
			<h2>Password Reset Request</h2>
			<p>You requested to reset your password. Click the link below to proceed:</p>
			<p><a href="%s">Reset Password</a></p>
			<p>This link will expire in %d minutes.</p>
			<p>If you didn't request this, please ignore this email.</p>
		</body>
		</html>
	`, resetURL, constants.PASSWORD_RESET_TOKEN_EXPIRY_MINUTES)

	notification := models2.Notification{
		Subject: "Password Reset Request",
		Content: emailContent,
		Type:    "email",
	}
	if err := s.EmailService.SendEmail(email, 0, notification); err != nil {
		log.Error().Err(err).Str("email", email).Msg("Failed to send password reset email")
		return fmt.Errorf("failed to send password reset email: %w", err)
	}

	// Log password reset request
	s.logAuditEvent(user.ID, models2.EventPasswordResetRequest, ipAddress, userAgent, true, map[string]interface{}{
		"email": email,
	})

	return nil
}

// ResetPassword resets user password using token
func (s *AuthService) ResetPassword(token, newPassword, ipAddress, userAgent string) error {
	// Validate token
	userID, err := utils2.ValidateToken(token, s.config.JWT.Secret, constants.EVENT_PASSWORD_RESET)
	if err != nil {
		return customErrors.ErrInvalidToken
	}

	// Find token in database
	resetToken, err := s.passwordResetRepo.FindByToken(token)
	if err != nil {
		return err
	}
	if resetToken == nil {
		return customErrors.ErrPasswordResetTokenNotFound
	}

	if !resetToken.IsValid() {
		if resetToken.Used {
			return customErrors.ErrPasswordResetTokenUsed
		}
		return customErrors.ErrPasswordResetTokenExpired
	}

	// Validate new password
	if err := utils2.ValidatePassword(newPassword); err != nil {
		return err
	}

	// Hash new password
	hashedPassword, err := utils2.HashPassword(newPassword)
	if err != nil {
		return err
	}

	// Update user password
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	_, err = s.userRepo.UpdateByEmail(map[string]interface{}{
		"password":              hashedPassword,
		"failed_login_attempts": 0,
		"locked_until":          nil,
	}, user.Email)
	if err != nil {
		return err
	}

	// Mark token as used
	if err := s.passwordResetRepo.MarkAsUsed(token); err != nil {
		log.Error().Err(err).Msg("Failed to mark reset token as used")
	}

	// Delete all other reset tokens for this user
	s.passwordResetRepo.DeleteByUserID(userID)

	// Log password reset
	s.logAuditEvent(userID, models2.EventPasswordReset, ipAddress, userAgent, true, map[string]interface{}{
		"method": "reset_token",
	})

	return nil
}

// ChangePassword changes user password (requires old password)
func (s *AuthService) ChangePassword(userID, oldPassword, newPassword, ipAddress, userAgent string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	// Verify old password
	if !utils2.CheckPasswordHash(oldPassword, user.Password) {
		s.logAuditEvent(userID, models2.EventPasswordChanged, ipAddress, userAgent, false, map[string]interface{}{
			"reason": "incorrect old password",
		})
		return customErrors.ErrInvalidCredentials
	}

	// Check if new password is same as old
	if utils2.CheckPasswordHash(newPassword, user.Password) {
		return customErrors.ErrSamePassword
	}

	// Validate new password
	if err := utils2.ValidatePassword(newPassword); err != nil {
		return err
	}

	// Hash new password
	hashedPassword, err := utils2.HashPassword(newPassword)
	if err != nil {
		return err
	}

	// Update password
	_, err = s.userRepo.UpdateByEmail(map[string]interface{}{
		"password": hashedPassword,
	}, user.Email)
	if err != nil {
		return err
	}

	// Log password change
	s.logAuditEvent(userID, models2.EventPasswordChanged, ipAddress, userAgent, true, map[string]interface{}{
		"method": "user_initiated",
	})

	return nil
}

// UpdateProfile updates user profile information
func (s *AuthService) UpdateProfile(userID, firstName, lastName string) (*models2.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	updateData := map[string]interface{}{}
	if firstName != "" {
		updateData["first_name"] = firstName
	}
	if lastName != "" {
		updateData["last_name"] = lastName
	}

	if len(updateData) == 0 {
		return &user, nil
	}

	updateData["updated_at"] = time.Now()

	updatedUser, err := s.userRepo.UpdateByEmail(updateData, user.Email)
	if err != nil {
		return nil, err
	}

	// Log profile update
	s.logAuditEvent(userID, models2.EventProfileUpdated, "", "", true, updateData)

	return &updatedUser, nil
}

// DeactivateAccount deactivates user account
func (s *AuthService) DeactivateAccount(userID, ipAddress, userAgent string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	_, err = s.userRepo.UpdateByEmail(map[string]interface{}{
		"status": constants.ACCOUNT_DEACTIVATED,
	}, user.Email)
	if err != nil {
		return err
	}

	// Invalidate all tokens
	s.Logout(userID)

	// Log account deactivation
	s.logAuditEvent(userID, models2.EventAccountDeactivated, ipAddress, userAgent, true, map[string]interface{}{
		"email": user.Email,
	})

	return nil
}

// DeleteAccount permanently deletes user account
func (s *AuthService) DeleteAccount(userID, ipAddress, userAgent string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	// Log account deletion before deleting
	s.logAuditEvent(userID, models2.EventAccountDeleted, ipAddress, userAgent, true, map[string]interface{}{
		"email": user.Email,
	})

	// Delete user
	if err := s.userRepo.DeleteByEmail(user.Email); err != nil {
		return err
	}

	// Clean up related data
	s.passwordResetRepo.DeleteByUserID(userID)
	s.Logout(userID)

	return nil
}

// RequestEmailChange initiates email change process
func (s *AuthService) RequestEmailChange(userID, newEmail, password string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	// Verify password
	if !utils2.CheckPasswordHash(password, user.Password) {
		return customErrors.ErrInvalidCredentials
	}

	// Validate new email
	if err := utils2.ValidateEmail(newEmail); err != nil {
		return err
	}

	// Check if email already exists
	existingUser, err := s.userRepo.FindByEmail(newEmail)
	if err == nil && existingUser.ID != "" {
		return customErrors.ErrEmailAlreadyExists
	}

	role, roleErr := s.roleRepo.FindByName(user.RoleName)
	if roleErr != nil {
		return roleErr
	}

	token, err := utils2.GenerateToken(newEmail,
		s.config.JWT.Secret, role.Name, role.Permissions,
		30,
		constants.EVENT_EMAIL_CHANGE)
	if err != nil {
		return err
	}

	// Send verification email to new email address
	verifyURL := fmt.Sprintf("%s/verify-email-change?token=%s", s.config.Host, token)
	emailContent := fmt.Sprintf(`
		<html>
		<body>
			<h2>Email Change Verification</h2>
			<p>You requested to change your email address. Click the link below to confirm:</p>
			<p><a href="%s">Verify Email Change</a></p>
			<p>This link will expire in 30 minutes.</p>
			<p>If you didn't request this, please ignore this email.</p>
		</body>
		</html>
	`, verifyURL)

	notification := models2.Notification{
		Subject: "Verify Email Change",
		Content: emailContent,
		Type:    "email",
	}
	if err := s.EmailService.SendEmail(newEmail, 0, notification); err != nil {
		return err
	}

	return nil
}

// ConfirmEmailChange confirms email change using token
func (s *AuthService) ConfirmEmailChange(token string) error {
	// Validate token
	payload, err := utils2.ValidateToken(token, s.config.JWT.Secret, constants.EVENT_EMAIL_CHANGE)
	if err != nil {
		return customErrors.ErrInvalidToken
	}

	// Parse userID and new email from payload
	parts := utils2.SplitString(payload, ":")
	if len(parts) != 2 {
		return customErrors.ErrInvalidToken
	}

	userID := parts[0]
	newEmail := parts[1]

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	oldEmail := user.Email

	// Update email
	_, err = s.userRepo.UpdateByEmail(map[string]interface{}{
		"email": newEmail,
	}, oldEmail)
	if err != nil {
		return err
	}

	// Log email change
	s.logAuditEvent(userID, models2.EventEmailChanged, "", "", true, map[string]interface{}{
		"old_email": oldEmail,
		"new_email": newEmail,
	})

	// Send notification to old email
	notificationContent := fmt.Sprintf(`
		<html>
		<body>
			<h2>Email Address Changed</h2>
			<p>Your email address has been changed from %s to %s.</p>
			<p>If you didn't make this change, please contact support immediately.</p>
		</body>
		</html>
	`, oldEmail, newEmail)

	notificationObj := models2.Notification{
		Subject: "Email Address Changed",
		Content: notificationContent,
		Type:    "email",
	}
	s.EmailService.SendEmail(oldEmail, 0, notificationObj)

	return nil
}

// GetAccountActivity retrieves audit logs for a user
func (s *AuthService) GetAccountActivity(userID string, limit int) ([]models2.AuditLog, error) {
	return s.auditLogRepo.FindByUserID(userID, limit)
}

// Logout invalidates user token
func (s *AuthService) Logout(userID string) error {
	cacheKey := fmt.Sprintf("token:%s", userID)
	// In production, you might want to add token to blacklist instead of just deleting
	return s.redisConnection.Delete(cacheKey)
}

func (s *AuthService) SSOLogin(email, ipAddress, userAgent string) (*models2.User, error) {
	// Handle Login without Password Verification
	/*
		1. Get User By Email
		2. Check Account Status
		3. Check User Role
		4. Generate Token
		5. Add Audit Log
	*/

	user, getUserErr := s.userRepo.FindByEmail(email)
	if getUserErr != nil {
		s.logAuditEvent(email, constants.EVENT_USER_LOGIN, ipAddress, userAgent, true, map[string]interface{}{"error": getUserErr})
		return nil, fmt.Errorf("failed to get user: %w", getUserErr)
	}
	if user.Status != constants.ACCOUNT_ACTIVATED {
		s.logAuditEvent(user.ID, constants.EVENT_USER_LOGIN, ipAddress, userAgent, true, map[string]interface{}{"error": "account not active"})
		return nil, fmt.Errorf("account is not activated")
	}

	userRole, getRoleErr := s.roleRepo.FindByName(constants.USER_ROLE)
	if getRoleErr != nil {
		return nil, fmt.Errorf("account is not activated")
	}
	if user.RoleName != constants.USER_ROLE {
		return nil, fmt.Errorf("failed to get role: %w", getRoleErr)
	}
	token, tokenErr := utils2.GenerateToken(email,
		s.config.JWT.Secret, userRole.Name, userRole.Permissions,
		30,
		constants.EVENT_EMAIL_CHANGE)
	if tokenErr != nil {
		s.logAuditEvent(user.ID, constants.EVENT_USER_LOGIN, ipAddress, userAgent, true, map[string]interface{}{"error": tokenErr})
		return nil, fmt.Errorf("failed to generate token: %w", tokenErr)
	}

	s.logAuditEvent(user.ID, constants.EVENT_USER_LOGIN, ipAddress, userAgent, true, map[string]interface{}{"success": true})

	user.Token = token
	return &user, nil
}

func (s *AuthService) SendVerificationEmail(email string) error {
	if err := utils2.ValidateEmail(email); err != nil {
		return err
	}

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return err
	}

	role, roleErr := s.roleRepo.FindByName(user.RoleName)
	if roleErr != nil {
		return roleErr
	}
	// Generate verification token
	token, err := utils2.GenerateToken(email, s.config.JWT.Secret, role.Name, role.Permissions, s.config.JWT.Expiration, constants.EVENT_USER_ACTIVATION)
	if err != nil {
		return fmt.Errorf("failed to generate verification token: %w", err)
	}

	for _, publisher := range s.config.RabbitMQ.Publishers {
		if publisher.Tag == constants.ACCOUNT_CREATED_PUBLISHER {

			// Send email
			emailPayload := models2.Notification{
				Subject: "Email Verification",
				Content: `<html><body><p>Click <a href="` + s.config.Host + `/api/v1/auth/verify?token=` + token + `&email=` + email + `">here</a> to verify your email.</p></body></html>`,
				Type:    "email",
			}

			publishEvent := models2.UserEvent{
				EventType: constants.EVENT_USER_CREATED,
				User: models2.User{
					Email: email,
				},
				Notification: emailPayload,
			}
			fmt.Printf("ACCOUNT CREATED %v", publishEvent)
			publishEventBody, publishMarshalErr := json.Marshal(publishEvent)
			if publishMarshalErr != nil {
				// return fmt.Errorf("failed to marshal publishEvent: %v", publishMarshalErr)
				s.logAuditEvent(email, "Payload Marshal Error: Publish Event", "", "", true, map[string]interface{}{
					"error": publishMarshalErr,
				})
			}
			publishErr := s.queueService.Publish(publisher.Exchange, publisher.RoutingKey, publishEventBody)
			if publishErr != nil {
				// return fmt.Errorf("failed to publish event : %v", publishEvent)
				s.logAuditEvent(email, "Payload Marshal Error: Publish Event", "", "", true, map[string]interface{}{
					"event": publishEvent,
				})
			}
		}
	}
	return nil
}

// VerifyIDToken verifies that an *oauth2.Token is a valid *oidc.IDToken.
func (s *AuthService) VerifyIDToken(ctx context.Context, token *oauth2.Token) (*oidc.IDToken, error) {
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, errors.New("no id_token field in oauth2 token")
	}

	oidcConfig := &oidc.Config{
		ClientID: s.Authenticator.ClientID,
	}

	return s.Authenticator.Verifier(oidcConfig).Verify(ctx, rawIDToken)
}
