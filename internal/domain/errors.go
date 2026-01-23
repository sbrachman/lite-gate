package domain

import (
	"errors"
	"regexp"
)

// Domain errors
var (
	ErrNotFound              = errors.New("not found")
	ErrAlreadyExists         = errors.New("already exists")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrForbidden             = errors.New("forbidden")
	ErrInvalidInput          = errors.New("invalid input")
	ErrNameRequired          = errors.New("name is required")
	ErrKeyRequired           = errors.New("key is required")
	ErrInvalidKey            = errors.New("key must contain only lowercase letters, numbers, and hyphens")
	ErrFlagTypeRequired      = errors.New("flag type is required")
	ErrInvalidFlagType       = errors.New("invalid flag type")
	ErrConditionRequired     = errors.New("condition is required")
	ErrInvalidRolloutPercent = errors.New("rollout percent must be between 0 and 100")
	ErrInvalidCondition      = errors.New("invalid condition expression")

	// Auth errors
	ErrInvalidCredentials      = errors.New("invalid email or password")
	ErrEmailAlreadyExists      = errors.New("email already exists")
	ErrWeakPassword            = errors.New("password is too weak")
	ErrPasswordComplexity      = errors.New("password must contain at least one uppercase letter, one lowercase letter, one number, and one special character")
	ErrInsufficientPermission  = errors.New("insufficient permissions")
	ErrCannotRemoveLastOwner   = errors.New("cannot remove the last owner of an organization")
	ErrNotOrganizationMember   = errors.New("not a member of this organization")
	ErrOrganizationRequired    = errors.New("organization is required")

	// Scheduled change errors
	ErrFlagIDRequired        = errors.New("flag ID is required")
	ErrEnvironmentIDRequired = errors.New("environment ID is required")
	ErrInvalidChangeType     = errors.New("invalid change type")
	ErrScheduledTimeInPast   = errors.New("scheduled time must be in the future")

	// Webhook errors
	ErrWebhookURLRequired    = errors.New("webhook URL is required")
	ErrWebhookEventsRequired = errors.New("at least one webhook event is required")
)

// validKeyRegex matches valid keys (lowercase letters, numbers, hyphens, underscores)
var validKeyRegex = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

// isValidKey checks if a key is valid
func isValidKey(key string) bool {
	return validKeyRegex.MatchString(key)
}
