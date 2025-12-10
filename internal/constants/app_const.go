package constants

const (
	EVENT_USER_LOGIN      string = "event_account_login"
	EVENT_USER_CREATED    string = "event_account_created"
	EVENT_USER_ACTIVATION string = "event_account_activation"
	EVENT_PASSWORD_RESET  string = "event_password_reset"
	EVENT_EMAIL_CHANGE    string = "event_email_change"

	ACCOUNT_ACTIVATED   = "ACTIVATED"
	ACCOUNT_INACTIVE    = "INACTIVE"
	ACCOUNT_DELETED     = "DELETED"
	ACCOUNT_SUSPENDED   = "SUSPENDED"
	ACCOUNT_PENDING     = "PENDING"
	ACCOUNT_LOCKED      = "LOCKED"
	ACCOUNT_DEACTIVATED = "DEACTIVATED"

	ACCOUNT_CREATED_PUBLISHER   = "account_created_publisher"
	ACCOUNT_CREATED_EXCHANGE    = "auth_exchange"
	ACCOUNT_CREATED_ROUTING_KEY = "event_account_created"

	// Rate limiting
	MAX_FAILED_LOGIN_ATTEMPTS = 5
	LOCKOUT_DURATION_MINUTES  = 15

	// Password reset
	PASSWORD_RESET_TOKEN_EXPIRY_MINUTES = 30
	PROVIDER_GOOGLE                     = "google"
	PROVIDER_AUTH0                      = "auth0"

	// Roles
	USER_ROLE = "user"

	// Login Type
	PASSWORD_LOGIN = "password_login"
	SSO_LOGIN      = "sso_login"
)
