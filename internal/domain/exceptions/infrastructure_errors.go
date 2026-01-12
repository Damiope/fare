package exceptions

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"
)

// InfrastructureError represents an infrastructure-level error
type InfrastructureError struct {
	Code        string
	Message     string
	Component   string
	Operation   string
	IsTemporary bool
	Details     map[string]interface{}
	Err         error
}

// NewInfrastructureError creates a new infrastructure error
func NewInfrastructureError(code, message, component, operation string, isTemporary bool, details map[string]interface{}) *InfrastructureError {
	return &InfrastructureError{
		Code:        code,
		Message:     message,
		Component:   component,
		Operation:   operation,
		IsTemporary: isTemporary,
		Details:     details,
	}
}

// WrapInfrastructureError wraps an existing error with infrastructure context
func WrapInfrastructureError(code, message, component, operation string, isTemporary bool, err error, details map[string]interface{}) *InfrastructureError {
	return &InfrastructureError{
		Code:        code,
		Message:     message,
		Component:   component,
		Operation:   operation,
		IsTemporary: isTemporary,
		Details:     details,
		Err:         err,
	}
}

// Error implements the error interface
func (e *InfrastructureError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s in %s.%s: %v", e.Code, e.Message, e.Component, e.Operation, e.Err)
	}
	return fmt.Sprintf("[%s] %s in %s.%s", e.Code, e.Message, e.Component, e.Operation)
}

// Unwrap returns the wrapped error
func (e *InfrastructureError) Unwrap() error {
	return e.Err
}

// Infrastructure error codes
const (
	// Database errors
	ErrDatabaseConnectionFailed    = "DATABASE_CONNECTION_FAILED"
	ErrDatabaseQueryFailed         = "DATABASE_QUERY_FAILED"
	ErrDatabaseTransactionFailed   = "DATABASE_TRANSACTION_FAILED"
	ErrDatabaseConstraintViolation = "DATABASE_CONSTRAINT_VIOLATION"
	ErrDatabaseTimeout             = "DATABASE_TIMEOUT"
	ErrDatabaseDeadlock            = "DATABASE_DEADLOCK"

	// Cache errors
	ErrCacheConnectionFailed    = "CACHE_CONNECTION_FAILED"
	ErrCacheOperationFailed     = "CACHE_OPERATION_FAILED"
	ErrCacheMiss                = "CACHE_MISS"
	ErrCacheSerializationFailed = "CACHE_SERIALIZATION_FAILED"

	// External service errors
	ErrExternalServiceUnavailable = "EXTERNAL_SERVICE_UNAVAILABLE"
	ErrExternalServiceTimeout     = "EXTERNAL_SERVICE_TIMEOUT"
	ErrExternalServiceError       = "EXTERNAL_SERVICE_ERROR"
	ErrInvalidResponseFormat      = "INVALID_RESPONSE_FORMAT"

	// Network errors
	ErrNetworkUnreachable  = "NETWORK_UNREACHABLE"
	ErrConnectionRefused   = "CONNECTION_REFUSED"
	ErrConnectionTimeout   = "CONNECTION_TIMEOUT"
	ErrDNSResolutionFailed = "DNS_RESOLUTION_FAILED"

	// File system errors
	ErrFileSystemError  = "FILE_SYSTEM_ERROR"
	ErrDiskFull         = "DISK_FULL"
	ErrPermissionDenied = "PERMISSION_DENIED"
	ErrFileNotFound     = "FILE_NOT_FOUND"

	// Queue errors
	ErrQueueConnectionFailed = "QUEUE_CONNECTION_FAILED"
	ErrQueuePublishFailed    = "QUEUE_PUBLISH_FAILED"
	ErrQueueConsumeFailed    = "QUEUE_CONSUME_FAILED"

	// Configuration errors
	ErrConfigurationMissing = "CONFIGURATION_MISSING"
	ErrConfigurationInvalid = "CONFIGURATION_INVALID"

	// Security errors
	ErrEncryptionFailed = "ENCRYPTION_FAILED"
	ErrDecryptionFailed = "DECRYPTION_FAILED"
	ErrHashingFailed    = "HASHING_FAILED"
	ErrSignatureInvalid = "SIGNATURE_INVALID"
)

// Predefined infrastructure errors
var (
	// Database errors
	DatabaseConnectionError = NewInfrastructureError(
		ErrDatabaseConnectionFailed,
		"failed to connect to database",
		"database",
		"connect",
		true,
		nil,
	)

	DatabaseQueryError = NewInfrastructureError(
		ErrDatabaseQueryFailed,
		"database query failed",
		"database",
		"query",
		false,
		nil,
	)

	DatabaseTimeoutError = NewInfrastructureError(
		ErrDatabaseTimeout,
		"database operation timed out",
		"database",
		"execute",
		true,
		nil,
	)

	// Cache errors
	CacheConnectionError = NewInfrastructureError(
		ErrCacheConnectionFailed,
		"failed to connect to cache",
		"cache",
		"connect",
		true,
		nil,
	)

	CacheOperationError = NewInfrastructureError(
		ErrCacheOperationFailed,
		"cache operation failed",
		"cache",
		"operation",
		false,
		nil,
	)

	// External service errors
	ExternalServiceInfraError = NewInfrastructureError(
		ErrExternalServiceError,
		"external service returned an error",
		"external_service",
		"call",
		true,
		nil,
	)

	ExternalServiceTimeoutError = NewInfrastructureError(
		ErrExternalServiceTimeout,
		"external service timeout",
		"external_service",
		"call",
		true,
		nil,
	)

	// Network errors
	NetworkError = NewInfrastructureError(
		ErrNetworkUnreachable,
		"network unreachable",
		"network",
		"connect",
		true,
		nil,
	)

	// File system errors
	FileSystemError = NewInfrastructureError(
		ErrFileSystemError,
		"file system operation failed",
		"filesystem",
		"operation",
		false,
		nil,
	)

	// Configuration errors
	ConfigurationError = NewInfrastructureError(
		ErrConfigurationMissing,
		"required configuration missing",
		"configuration",
		"load",
		false,
		nil,
	)
)

// Database-specific errors
type DatabaseError struct {
	Query      string
	Params     []interface{}
	ErrorType  string // "unique_violation", "foreign_key_violation", etc.
	Constraint string
	Table      string
	Err        error
}

func (d *DatabaseError) Error() string {
	return fmt.Sprintf("Database error on query '%s': %v", d.Query, d.Err)
}

func NewDatabaseError(query string, params []interface{}, err error) *DatabaseError {
	return &DatabaseError{
		Query:  query,
		Params: params,
		Err:    err,
	}
}

// Cache-specific errors
type CacheError struct {
	Key       string
	Operation string // "get", "set", "delete", etc.
	Err       error
}

func (c *CacheError) Error() string {
	return fmt.Sprintf("Cache error on %s operation for key '%s': %v", c.Operation, c.Key, c.Err)
}

func NewCacheError(key, operation string, err error) *CacheError {
	return &CacheError{
		Key:       key,
		Operation: operation,
		Err:       err,
	}
}

// External service errors
type ExternalServiceError struct {
	ServiceName string
	Endpoint    string
	Method      string
	StatusCode  int
	Response    string
	Err         error
}

func (e *ExternalServiceError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("External service %s error on %s %s: %v", e.ServiceName, e.Method, e.Endpoint, e.Err)
	}
	return fmt.Sprintf("External service %s error on %s %s: status %d", e.ServiceName, e.Method, e.Endpoint, e.StatusCode)
}

func NewExternalServiceError(serviceName, endpoint, method string, statusCode int, response string, err error) *ExternalServiceError {
	return &ExternalServiceError{
		ServiceName: serviceName,
		Endpoint:    endpoint,
		Method:      method,
		StatusCode:  statusCode,
		Response:    response,
		Err:         err,
	}
}

// Network error detection
func IsNetworkError(err error) bool {
	if err == nil {
		return false
	}

	// Check for net.OpError
	var netErr *net.OpError
	if errors.As(err, &netErr) {
		return true
	}

	// Check for DNS error
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}

	// Check for timeout
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	return false
}

// Retryable error detection
func IsRetryableError(err error) bool {
	if infraErr := ExtractInfrastructureError(err); infraErr != nil {
		return infraErr.IsTemporary
	}

	// Network errors are usually retryable
	if IsNetworkError(err) {
		return true
	}

	// Timeout errors are retryable
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	// Database deadlocks are retryable
	if infraErr := ExtractInfrastructureError(err); infraErr != nil && infraErr.Code == ErrDatabaseDeadlock {
		return true
	}

	return false
}

// IsInfrastructureError checks if an error is an infrastructure error
func IsInfrastructureError(err error) bool {
	var infraErr *InfrastructureError
	return errors.As(err, &infraErr)
}

// ExtractInfrastructureError extracts infrastructure error from error chain
func ExtractInfrastructureError(err error) *InfrastructureError {
	var infraErr *InfrastructureError
	if errors.As(err, &infraErr) {
		return infraErr
	}
	return nil
}

// Error recovery strategies
type RecoveryStrategy string

const (
	StrategyRetry        RecoveryStrategy = "retry"
	StrategyFallback     RecoveryStrategy = "fallback"
	StrategyCircuitBreak RecoveryStrategy = "circuit_break"
	StrategyFailFast     RecoveryStrategy = "fail_fast"
)

// GetRecoveryStrategy determines recovery strategy for an error
func GetRecoveryStrategy(err error) RecoveryStrategy {
	if IsInfrastructureError(err) {
		infraErr := ExtractInfrastructureError(err)
		if infraErr.IsTemporary {
			return StrategyRetry
		}
	}

	if IsNetworkError(err) {
		return StrategyRetry
	}

	return StrategyFailFast
}

// Error metrics tracking
type ErrorMetrics struct {
	ErrorCode   string
	Component   string
	Operation   string
	Count       int64
	FirstSeen   time.Time
	LastSeen    time.Time
	IsTemporary bool
}

func TrackError(err error, component, operation string) *ErrorMetrics {
	var metrics *ErrorMetrics

	if infraErr := ExtractInfrastructureError(err); infraErr != nil {
		metrics = &ErrorMetrics{
			ErrorCode:   infraErr.Code,
			Component:   infraErr.Component,
			Operation:   infraErr.Operation,
			IsTemporary: infraErr.IsTemporary,
		}
	} else if appErr := ExtractApplicationError(err); appErr != nil {
		metrics = &ErrorMetrics{
			ErrorCode: appErr.Code,
			Component: "application",
			Operation: appErr.Operation,
		}
	} else if domainErr := ExtractDomainError(err); domainErr != nil {
		metrics = &ErrorMetrics{
			ErrorCode: domainErr.Code,
			Component: "domain",
			Operation: "business_rule",
		}
	} else {
		metrics = &ErrorMetrics{
			ErrorCode: "UNKNOWN",
			Component: "unknown",
			Operation: operation,
		}
	}

	metrics.Count = 1
	metrics.FirstSeen = time.Now()
	metrics.LastSeen = time.Now()

	return metrics
}
