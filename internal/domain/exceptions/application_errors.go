package exceptions

import (
	"errors"
	"fmt"
	"time"
)

// ApplicationError represents an application-level error
type ApplicationError struct {
	Code       string
	Message    string
	Operation  string
	StatusCode int
	Details    map[string]interface{}
	Err        error
}

// Creates a new application error from scratch.
// Use this when you are generating an error not caused by another error, e.g., a validation failure.
func NewApplicationError(code, message, operation string, statusCode int, details map[string]interface{}) *ApplicationError {
	return &ApplicationError{
		Code:       code,
		Message:    message,
		Operation:  operation,
		StatusCode: statusCode,
		Details:    details,
	}
}

// Wraps an existing error with application context.
// Keeps the original error in Err.
// Adds application-specific info like Code, Message, Operation.
// Useful for error propagation without losing the original error.
func WrapApplicationError(code, message, operation string, statusCode int, err error, details map[string]interface{}) *ApplicationError {
	return &ApplicationError{
		Code:       code,
		Message:    message,
		Operation:  operation,
		StatusCode: statusCode,
		Details:    details,
		Err:        err,
	}
}

// Implements the error interface so ApplicationError can be treated like a normal Go error.
// If Err exists, includes it in the string.
// Useful for logging or printing the error.
func (e *ApplicationError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s in %s: %v", e.Code, e.Message, e.Operation, e.Err)
	}
	return fmt.Sprintf("[%s] %s in %s", e.Code, e.Message, e.Operation)
}

// Supports Go’s error unwrapping using errors.Is and errors.As.
// Returns the original wrapped error.
// Allows chaining errors so higher-level code can inspect the root cause.
func (e *ApplicationError) Unwrap() error {
	return e.Err
}

// Defines standardized error codes for your application.
// Makes error handling consistent.
// Codes can be used in API responses, logging, or error mapping.
const (
	// Use case errors
	ErrUseCaseExecutionFailed = "USE_CASE_EXECUTION_FAILED"
	ErrInvalidInput           = "INVALID_INPUT"
	ErrValidationFailed       = "VALIDATION_FAILED"
	ErrUnauthorizedOperation  = "UNAUTHORIZED_OPERATION"
	ErrResourceNotFound       = "RESOURCE_NOT_FOUND"
	ErrResourceConflict       = "RESOURCE_CONFLICT"
	ErrBusinessRuleViolation  = "BUSINESS_RULE_VIOLATION"
	ErrOperationNotAllowed    = "OPERATION_NOT_ALLOWED"
	ErrExternalServiceFailed  = "EXTERNAL_SERVICE_FAILED"

	// Authentication errors
	ErrAuthenticationFailed    = "AUTHENTICATION_FAILED"
	ErrInvalidCredentials      = "INVALID_CREDENTIALS"
	ErrTokenExpired            = "TOKEN_EXPIRED"
	ErrTokenInvalid            = "TOKEN_INVALID"
	ErrTokenRevoked            = "TOKEN_REVOKED"
	ErrInsufficientPermissions = "INSUFFICIENT_PERMISSIONS"
	ErrAccountLocked           = "ACCOUNT_LOCKED"

	// Payment errors
	ErrPaymentProcessingFailed   = "PAYMENT_PROCESSING_FAILED"
	ErrPaymentVerificationFailed = "PAYMENT_VERIFICATION_FAILED"
	ErrPaymentGatewayError       = "PAYMENT_GATEWAY_ERROR"
	ErrRefundFailed              = "REFUND_FAILED"
	ErrWithdrawalFailed          = "WITHDRAWAL_FAILED"

	// Notification errors
	ErrNotificationFailed     = "NOTIFICATION_FAILED"
	ErrEmailSendingFailed     = "EMAIL_SENDING_FAILED"
	ErrSMSSendingFailed       = "SMS_SENDING_FAILED"
	ErrPushNotificationFailed = "PUSH_NOTIFICATION_FAILED"

	// File handling errors
	ErrFileUploadFailed     = "FILE_UPLOAD_FAILED"
	ErrFileProcessingFailed = "FILE_PROCESSING_FAILED"
	ErrInvalidFileFormat    = "INVALID_FILE_FORMAT"
	ErrFileSizeExceeded     = "FILE_SIZE_EXCEEDED"

	// Rate limiting errors
	ErrRateLimitExceeded = "RATE_LIMIT_EXCEEDED"
)

// Predefined application errors
var (
	// Authentication errors
	AuthenticationError = NewApplicationError(
		ErrAuthenticationFailed,
		"authentication failed",
		"authenticate_user",
		401,
		nil,
	)

	InvalidCredentialsError = NewApplicationError(
		ErrInvalidCredentials,
		"invalid email or password",
		"login",
		401,
		nil,
	)

	TokenExpiredError = NewApplicationError(
		ErrTokenExpired,
		"token has expired",
		"validate_token",
		401,
		nil,
	)

	InsufficientPermissionsError = NewApplicationError(
		ErrInsufficientPermissions,
		"insufficient permissions to perform this action",
		"authorize",
		403,
		nil,
	)

	// Validation errors
	ValidationAppError = NewApplicationError(
		ErrValidationFailed,
		"input validation failed",
		"validate_input",
		400,
		nil,
	)

	InvalidInputError = NewApplicationError(
		ErrInvalidInput,
		"invalid input provided",
		"process_input",
		400,
		nil,
	)

	// Resource errors
	ResourceNotFoundError = NewApplicationError(
		ErrResourceNotFound,
		"requested resource not found",
		"find_resource",
		404,
		nil,
	)

	ResourceConflictError = NewApplicationError(
		ErrResourceConflict,
		"resource conflict detected",
		"create_resource",
		409,
		nil,
	)

	// Business errors
	BusinessRuleViolationError = NewApplicationError(
		ErrBusinessRuleViolation,
		"business rule violation",
		"enforce_business_rules",
		422,
		nil,
	)

	OperationNotAllowedError = NewApplicationError(
		ErrOperationNotAllowed,
		"operation not allowed in current state",
		"check_operation",
		400,
		nil,
	)

	// Payment errors
	PaymentProcessingError = NewApplicationError(
		ErrPaymentProcessingFailed,
		"payment processing failed",
		"process_payment",
		500,
		nil,
	)

	PaymentVerificationError = NewApplicationError(
		ErrPaymentVerificationFailed,
		"payment verification failed",
		"verify_payment",
		400,
		nil,
	)

	// Rate limiting
	RateLimitExceededError = NewApplicationError(
		ErrRateLimitExceeded,
		"rate limit exceeded",
		"check_rate_limit",
		429,
		nil,
	)
)

// UseCaseError represents a use case execution error
type UseCaseError struct {
	UseCaseName string
	Input       interface{}
	Reason      string
	Steps       []string
}

func (u *UseCaseError) Error() string {
	return fmt.Sprintf("Use case '%s' failed: %s", u.UseCaseName, u.Reason)
}

// Use case error helpers
func NewUseCaseError(useCaseName, reason string, input interface{}) *UseCaseError {
	return &UseCaseError{
		UseCaseName: useCaseName,
		Input:       input,
		Reason:      reason,
	}
}

// InputValidationError represents input validation failure
type InputValidationError struct {
	Field   string
	Value   interface{}
	Rule    string
	Message string
}

func (i *InputValidationError) Error() string {
	return fmt.Sprintf("Validation failed for field '%s': %s (rule: %s)", i.Field, i.Message, i.Rule)
}

// AuthorizationError represents authorization failure
type AuthorizationError struct {
	UserID              string
	Resource            string
	Action              string
	RequiredRole        string
	RequiredPermissions []string
}

func (a *AuthorizationError) Error() string {
	return fmt.Sprintf("User %s not authorized to %s %s", a.UserID, a.Action, a.Resource)
}

// IsApplicationError checks if an error is an application error
func IsApplicationError(err error) bool {
	var appErr *ApplicationError
	return errors.As(err, &appErr)
}

// ExtractApplicationError extracts application error from error chain
func ExtractApplicationError(err error) *ApplicationError {
	var appErr *ApplicationError
	if errors.As(err, &appErr) {
		return appErr
	}
	return nil
}

// Error mapping to HTTP status codes
func GetHTTPStatusCode(err error) int {
	if appErr := ExtractApplicationError(err); appErr != nil {
		return appErr.StatusCode
	}

	// Map domain errors to appropriate status codes
	if domainErr := ExtractDomainError(err); domainErr != nil {
		switch domainErr.Code {
		case ErrUserNotFound, ErrTripNotFound, ErrBookingNotFound:
			return 404
		case ErrInsufficientFunds, ErrNoSeatsAvailable:
			return 400
		case ErrUserDeactivated, ErrUserNotVerified:
			return 403
		default:
			return 400
		}
	}

	// Default to 500 for unknown errors
	return 500
}

// Error response structure for API
type ErrorResponse struct {
	Code      string                 `json:"code"`
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details,omitempty"`
	Timestamp string                 `json:"timestamp"`
	RequestID string                 `json:"request_id,omitempty"`
}

// Convert error to API response
func ToErrorResponse(err error, requestID string) ErrorResponse {
	timestamp := time.Now().UTC().Format(time.RFC3339)

	if appErr := ExtractApplicationError(err); appErr != nil {
		return ErrorResponse{
			Code:      appErr.Code,
			Message:   appErr.Message,
			Details:   appErr.Details,
			Timestamp: timestamp,
			RequestID: requestID,
		}
	}

	if domainErr := ExtractDomainError(err); domainErr != nil {
		return ErrorResponse{
			Code:      domainErr.Code,
			Message:   domainErr.Message,
			Details:   domainErr.Details,
			Timestamp: timestamp,
			RequestID: requestID,
		}
	}

	// Generic error
	return ErrorResponse{
		Code:      "INTERNAL_ERROR",
		Message:   err.Error(),
		Timestamp: timestamp,
		RequestID: requestID,
	}
}
