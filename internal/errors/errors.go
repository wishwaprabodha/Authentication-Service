package errors

import "errors"

// pull the error strings from a constant file

var ErrEmailAlreadyExists = errors.New("email already exists")
var ErrUserNotFound = errors.New("user not found")
var ErrInvalidToken = errors.New("invalid token")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUserAlreadyExists = errors.New("user already exists")
var ErrNoDocuments = errors.New("mongo: no documents in result")
var ErrAccountLocked = errors.New("account is locked due to too many failed login attempts")
var ErrAccountDeactivated = errors.New("account is deactivated")
var ErrPasswordResetTokenExpired = errors.New("password reset token has expired")
var ErrPasswordResetTokenUsed = errors.New("password reset token has already been used")
var ErrPasswordResetTokenNotFound = errors.New("password reset token not found")
var ErrSamePassword = errors.New("new password cannot be the same as the old password")
var ErrWeakPassword = errors.New("password does not meet security requirements")
var ErrRateLimitExceeded = errors.New("rate limit exceeded, please try again later")
