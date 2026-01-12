package exceptions

import (
	"errors"
	"fmt"
)

// DomainError represents a domain-level error
type DomainError struct {
	Code    string
	Message string
	Details map[string]interface{}
	Err     error
}

// NewDomainError creates a new domain error
func NewDomainError(code, message string, details map[string]interface{}) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// WrapDomainError wraps an existing error with domain context
func WrapDomainError(code, message string, err error, details map[string]interface{}) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Details: details,
		Err:     err,
	}
}

// Error implements the error interface
func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s - %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the wrapped error
func (e *DomainError) Unwrap() error {
	return e.Err
}

// Domain error codes
const (
	// User domain errors
	ErrInvalidEmail      = "DOMAIN_INVALID_EMAIL"
	ErrInvalidPhone      = "DOMAIN_INVALID_PHONE"
	ErrInvalidPassword   = "DOMAIN_INVALID_PASSWORD"
	ErrInvalidGender     = "DOMAIN_INVALID_GENDER"
	ErrUserNotFound      = "DOMAIN_USER_NOT_FOUND"
	ErrUserDeactivated   = "DOMAIN_USER_DEACTIVATED"
	ErrUserNotVerified   = "DOMAIN_USER_NOT_VERIFIED"
	ErrInsufficientFunds = "DOMAIN_INSUFFICIENT_FUNDS"

	// Trip domain errors
	ErrInvalidLocation      = "DOMAIN_INVALID_LOCATION"
	ErrInvalidFare          = "DOMAIN_INVALID_FARE"
	ErrInvalidSeats         = "DOMAIN_INVALID_SEATS"
	ErrInvalidDepartureTime = "DOMAIN_INVALID_DEPARTURE_TIME"
	ErrTripNotFound         = "DOMAIN_TRIP_NOT_FOUND"
	ErrTripNotActive        = "DOMAIN_TRIP_NOT_ACTIVE"
	ErrNoSeatsAvailable     = "DOMAIN_NO_SEATS_AVAILABLE"
	ErrGenderMismatch       = "DOMAIN_GENDER_MISMATCH"
	ErrTripAlreadyStarted   = "DOMAIN_TRIP_ALREADY_STARTED"
	ErrTripAlreadyCompleted = "DOMAIN_TRIP_ALREADY_COMPLETED"
	ErrTripAlreadyCancelled = "DOMAIN_TRIP_ALREADY_CANCELLED"
	ErrTripInPast           = "DOMAIN_TRIP_IN_PAST"

	// Booking domain errors
	ErrBookingNotFound         = "DOMAIN_BOOKING_NOT_FOUND"
	ErrBookingNotConfirmed     = "DOMAIN_BOOKING_NOT_CONFIRMED"
	ErrBookingAlreadyCancelled = "DOMAIN_BOOKING_ALREADY_CANCELLED"
	ErrBookingAlreadyCompleted = "DOMAIN_BOOKING_ALREADY_COMPLETED"
	ErrDuplicateBooking        = "DOMAIN_DUPLICATE_BOOKING"
	ErrPassengerIsOwner        = "DOMAIN_PASSENGER_IS_OWNER"

	// Payment domain errors
	ErrInvalidAmount           = "DOMAIN_INVALID_AMOUNT"
	ErrPaymentNotFound         = "DOMAIN_PAYMENT_NOT_FOUND"
	ErrPaymentAlreadyProcessed = "DOMAIN_PAYMENT_ALREADY_PROCESSED"
	ErrPaymentFailed           = "DOMAIN_PAYMENT_FAILED"
	ErrInvalidPaymentReference = "DOMAIN_INVALID_PAYMENT_REFERENCE"

	// Rating domain errors
	ErrInvalidRating              = "DOMAIN_INVALID_RATING"
	ErrRatingNotFound             = "DOMAIN_RATING_NOT_FOUND"
	ErrAlreadyRated               = "DOMAIN_ALREADY_RATED"
	ErrCannotRateBeforeCompletion = "DOMAIN_CANNOT_RATE_BEFORE_COMPLETION"

	// Car domain errors
	ErrCarNotFound        = "DOMAIN_CAR_NOT_FOUND"
	ErrInvalidPlateNumber = "DOMAIN_INVALID_PLATE_NUMBER"
	ErrCarAlreadyExists   = "DOMAIN_CAR_ALREADY_EXISTS"
)

// Predefined domain errors
var (
	// User errors
	EmailRequiredError    = NewDomainError(ErrInvalidEmail, "email is required", nil)
	PhoneRequiredError    = NewDomainError(ErrInvalidPhone, "phone number is required", nil)
	PasswordRequiredError = NewDomainError(ErrInvalidPassword, "password is required", nil)
	InvalidEmailError     = NewDomainError(ErrInvalidEmail, "invalid email format", nil)
	InvalidPhoneError     = NewDomainError(ErrInvalidPhone, "invalid phone number format", nil)
	WeakPasswordError     = NewDomainError(ErrInvalidPassword, "password does not meet security requirements", nil)
	UserNotFoundError     = NewDomainError(ErrUserNotFound, "user not found", nil)
	UserDeactivatedError  = NewDomainError(ErrUserDeactivated, "user account is deactivated", nil)
	UserNotVerifiedError  = NewDomainError(ErrUserNotVerified, "user email is not verified", nil)

	// Trip errors
	InvalidFareError      = NewDomainError(ErrInvalidFare, "fare must be positive", nil)
	InvalidSeatsError     = NewDomainError(ErrInvalidSeats, "seats must be greater than 0", nil)
	InvalidDepartureError = NewDomainError(ErrInvalidDepartureTime, "departure time must be in the future", nil)
	NoSeatsAvailableError = NewDomainError(ErrNoSeatsAvailable, "no seats available on this trip", nil)
	GenderMismatchError   = NewDomainError(ErrGenderMismatch, "does not meet gender preference for this trip", nil)
	TripInPastError       = NewDomainError(ErrTripInPast, "cannot book a trip that has already departed", nil)

	// Booking errors
	DuplicateBookingError = NewDomainError(ErrDuplicateBooking, "you have already booked this trip", nil)
	PassengerIsOwnerError = NewDomainError(ErrPassengerIsOwner, "cannot book your own trip", nil)

	// Payment errors
	InsufficientFundsError = NewDomainError(ErrInsufficientFunds, "insufficient funds in wallet", nil)
	InvalidAmountError     = NewDomainError(ErrInvalidAmount, "amount must be greater than 0", nil)

	// Rating errors
	InvalidRatingError = NewDomainError(ErrInvalidRating, "rating must be between 1 and 5", nil)
	AlreadyRatedError  = NewDomainError(ErrAlreadyRated, "you have already rated this trip", nil)
)

// IsDomainError checks if an error is a domain error
func IsDomainError(err error) bool {
	var domainErr *DomainError
	return errors.As(err, &domainErr)
}

// ExtractDomainError extracts domain error from error chain
func ExtractDomainError(err error) *DomainError {
	var domainErr *DomainError
	if errors.As(err, &domainErr) {
		return domainErr
	}
	return nil
}

// Business rule validation errors
type BusinessRuleViolation struct {
	Rule    string
	Message string
	Details map[string]interface{}
}

func (b *BusinessRuleViolation) Error() string {
	return fmt.Sprintf("Business rule violation [%s]: %s", b.Rule, b.Message)
}

// Business rules
const (
	RuleMinimumFare         = "MINIMUM_FARE"
	RuleMaximumSeats        = "MAXIMUM_SEATS"
	RuleAdvanceBooking      = "ADVANCE_BOOKING"
	RouteAlignment          = "ROUTE_ALIGNMENT"
	SameGenderPreference    = "SAME_GENDER_PREFERENCE"
	ValidDepartureWindow    = "VALID_DEPARTURE_WINDOW"
	SufficientWalletBalance = "SUFFICIENT_WALLET_BALANCE"
)

// Business rule errors
var (
	MinimumFareViolation = &BusinessRuleViolation{
		Rule:    RuleMinimumFare,
		Message: "Fare must be at least ₦1000",
		Details: map[string]interface{}{
			"minimum_fare": 1000,
			"currency":     "NGN",
		},
	}

	MaximumSeatsViolation = &BusinessRuleViolation{
		Rule:    RuleMaximumSeats,
		Message: "Maximum 10 seats per trip",
		Details: map[string]interface{}{
			"maximum_seats": 10,
		},
	}

	AdvanceBookingViolation = &BusinessRuleViolation{
		Rule:    RuleAdvanceBooking,
		Message: "Must book at least 30 minutes before departure",
		Details: map[string]interface{}{
			"minimum_advance_minutes": 30,
		},
	}
)

// ValueObject validation errors
type ValidationError struct {
	Field  string
	Value  interface{}
	Reason string
}

func (v *ValidationError) Error() string {
	return fmt.Sprintf("Validation error for field '%s' with value '%v': %s", v.Field, v.Value, v.Reason)
}

// Aggregate errors
type AggregateError struct {
	Errors []error
}

func (a *AggregateError) Error() string {
	messages := make([]string, len(a.Errors))
	for i, err := range a.Errors {
		messages[i] = err.Error()
	}
	return fmt.Sprintf("Multiple errors: %v", messages)
}

func (a *AggregateError) Add(err error) {
	a.Errors = append(a.Errors, err)
}

func (a *AggregateError) HasErrors() bool {
	return len(a.Errors) > 0
}
