package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type SSOProvider string

type SSOService struct {
	config          config.AppConfig
	authService     IAuthService
	redisConnection db.IRedisConnection
	googleConfig    *oauth2.Config
	auth0Config     *oauth2.Config
	auth0Verifier   *oidc.IDTokenVerifier
}
type SSOUserInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Provider      string `json:"provider"`
}

type ISSOService interface {
	GetAuthURL(provider SSOProvider, state string) (string, error)
	ProcessSSOLogin(userInfo *SSOUserInfo, ipAddress, userAgent string) (string, *models.User, error)
	GenerateStateToken() (string, error)
	ValidateStateToken(state string) error
	HandleCallback(ctx context.Context, provider SSOProvider, code string) (*SSOUserInfo, error)
}

func NewSSOService(
	cfg config.AppConfig,
	authService IAuthService,
	redisConnection db.IRedisConnection,
) *SSOService {
	ssoService := &SSOService{
		config:          cfg,
		authService:     authService,
		redisConnection: redisConnection,
	}
	// Initialize Google OAuth
	ssoService.googleConfig = &oauth2.Config{
		ClientID:     cfg.SSOConfig.Google.ClientID,
		ClientSecret: cfg.SSOConfig.Google.ClientSecret,
		RedirectURL:  cfg.SSOConfig.Google.RedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}
	// Initialize Auth0
	if cfg.SSOConfig.Auth0.Domain != "" {
		provider, err := oidc.NewProvider(
			context.Background(),
			"https://"+cfg.SSOConfig.Auth0.Domain+"/",
		)
		if err == nil {
			ssoService.auth0Config = &oauth2.Config{
				ClientID:     cfg.SSOConfig.Auth0.ClientID,
				ClientSecret: cfg.SSOConfig.Auth0.ClientSecret,
				RedirectURL:  cfg.SSOConfig.Auth0.RedirectURL,
				Endpoint:     provider.Endpoint(),
				Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
			}
			ssoService.auth0Verifier = provider.Verifier(&oidc.Config{
				ClientID: cfg.SSOConfig.Auth0.ClientID,
			})
		}
	}
	return ssoService
}

// GenerateStateToken creates a secure random state token for CSRF protection
func (s *SSOService) GenerateStateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	state := base64.URLEncoding.EncodeToString(b)

	// Store state in Redis with 10-minute expiration
	cacheKey := fmt.Sprintf("sso_state:%s", state)
	if err := s.redisConnection.Set(cacheKey, "valid", 10*time.Minute); err != nil {
		return "", err
	}

	return state, nil
}

// ValidateStateToken verifies the state token
func (s *SSOService) ValidateStateToken(state string) error {
	cacheKey := fmt.Sprintf("sso_state:%s", state)
	_, err := s.redisConnection.Get(cacheKey)
	if err != nil {
		return fmt.Errorf("invalid or expired state token")
	}

	// Delete the state token after validation (one-time use)
	redisErr := s.redisConnection.Delete(cacheKey)
	if redisErr != nil {
		return redisErr
	}
	return nil
}

// GetAuthURL returns the OAuth authorization URL for the provider
func (s *SSOService) GetAuthURL(provider SSOProvider, state string) (string, error) {
	switch provider {
	case constants.PROVIDER_GOOGLE:
		return s.googleConfig.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
	case constants.PROVIDER_AUTH0:
		if s.auth0Config == nil {
			return "", fmt.Errorf("auth0 not configured")
		}
		return s.auth0Config.AuthCodeURL(state), nil
	default:
		return "", fmt.Errorf("unsupported provider: %s", provider)
	}
}

// HandleCallback processes the OAuth callback
func (s *SSOService) HandleCallback(ctx context.Context, provider SSOProvider, code string) (*SSOUserInfo, error) {
	var oAuthConfig *oauth2.Config

	switch provider {
	case constants.PROVIDER_GOOGLE:
		oAuthConfig = s.googleConfig
	case constants.PROVIDER_AUTH0:
		oAuthConfig = s.auth0Config
	default:
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}
	// Exchange code for token
	token, err := oAuthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}
	// Get user info
	return s.fetchUserInfo(ctx, provider, token)
}

// fetchUserInfo retrieves user information from the provider
func (s *SSOService) fetchUserInfo(
	ctx context.Context,
	provider SSOProvider,
	token *oauth2.Token,
) (*SSOUserInfo, error) {
	switch provider {
	case constants.PROVIDER_GOOGLE:
		return s.fetchGoogleUserInfo(ctx, token)
	case constants.PROVIDER_AUTH0:
		return s.fetchAuth0UserInfo(ctx, token)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}
}

// fetchGoogleUserInfo gets user info from Google
func (s *SSOService) fetchGoogleUserInfo(
	ctx context.Context,
	token *oauth2.Token,
) (*SSOUserInfo, error) {
	client := s.googleConfig.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v3/userinfo")
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: status %d", resp.StatusCode)
	}
	var userInfo SSOUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	userInfo.Provider = string(constants.PROVIDER_GOOGLE)
	return &userInfo, nil
}

// fetchAuth0UserInfo gets user info from Auth0
func (s *SSOService) fetchAuth0UserInfo(
	ctx context.Context,
	token *oauth2.Token,
) (*SSOUserInfo, error) {
	// Verify ID token
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, fmt.Errorf("no id_token in token response")
	}
	idToken, err := s.auth0Verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("failed to verify ID token: %w", err)
	}
	var userInfo SSOUserInfo
	if err := idToken.Claims(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to parse claims: %w", err)
	}

	userInfo.Provider = string(constants.PROVIDER_AUTH0)
	return &userInfo, nil
}

// ProcessSSOLogin creates or updates user and generates JWT
func (s *SSOService) ProcessSSOLogin(userInfo *SSOUserInfo, ipAddress, userAgent string) (string, *models.User, error) {
	// Check if user exists
	user, err := s.authService.GetUserByEmail(userInfo.Email)

	if err != nil {
		// User doesn't exist - create new user
		firstName := userInfo.GivenName
		if firstName == "" {
			firstName = userInfo.Name
		}
		lastName := userInfo.FamilyName

		// Generate a random password (won't be used for SSO login)
		randomPassword := generateRandomPassword()

		user, err = s.authService.Register(userInfo.Email, randomPassword, firstName, lastName, "user")
		if err != nil {
			return "", nil, fmt.Errorf("failed to create user: %w", err)
		}

		// Auto-activate SSO users
		if err := s.authService.ActivateAccount(userInfo.Email, ""); err != nil {
			// Log but don't fail - user is created
		}
	}
	// Generate JWT token for the user
	// Separate Login Flow Required for SSO Login, Cannot verify the Password
	token, _, err := s.authService.Login(userInfo.Email, "", ipAddress, userAgent, constants.SSO_LOGIN)
	return token, user, nil
}

func generateRandomPassword() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}
