package config

import "time"

// Application constants
const (
	AppName        = "Fare"
	AppVersion     = "1.0.0"
	AppDescription = "Ride-sharing platform connecting car owners with passengers"

	// Environment
	EnvDevelopment = "development"
	EnvStaging     = "staging"
	EnvProduction  = "production"

	// Default timezone
	DefaultTimezone = "Africa/Lagos"

	// Default locale
	DefaultLocale = "en_NG"
)

// User roles
const (
	RoleCarOwner  = "car_owner"
	RolePassenger = "passenger"
	RoleAdmin     = "admin"
	RoleSupport   = "support"
)

// User statuses
const (
	UserStatusActive    = "active"
	UserStatusInactive  = "inactive"
	UserStatusSuspended = "suspended"
	UserStatusPending   = "pending"
)

// Trip statuses
const (
	TripStatusScheduled = "scheduled"
	TripStatusActive    = "active"
	TripStatusCompleted = "completed"
	TripStatusCancelled = "cancelled"
)

// Booking statuses
const (
	BookingStatusPending   = "pending"
	BookingStatusConfirmed = "confirmed"
	BookingStatusCancelled = "cancelled"
	BookingStatusCompleted = "completed"
)

// Payment statuses
const (
	PaymentStatusPending    = "pending"
	PaymentStatusSuccess    = "success"
	PaymentStatusFailed     = "failed"
	PaymentStatusRefunded   = "refunded"
	PaymentStatusProcessing = "processing"
)

// Transaction types
const (
	TransactionTypeCredit = "credit"
	TransactionTypeDebit  = "debit"
)

// Transaction purposes
const (
	TransactionPurposeWalletFunding = "wallet_funding"
	TransactionPurposeTripBooking   = "trip_booking"
	TransactionPurposeWithdrawal    = "withdrawal"
	TransactionPurposeRefund        = "refund"
	TransactionPurposeCommission    = "commission"
)

// Notification types
const (
	NotificationTypeTripCreated      = "trip_created"
	NotificationTypeTripUpdated      = "trip_updated"
	NotificationTypeTripCancelled    = "trip_cancelled"
	NotificationTypeBookingCreated   = "booking_created"
	NotificationTypeBookingConfirmed = "booking_confirmed"
	NotificationTypeBookingCancelled = "booking_cancelled"
	NotificationTypePaymentSuccess   = "payment_success"
	NotificationTypePaymentFailed    = "payment_failed"
	NotificationTypeRideStarted      = "ride_started"
	NotificationTypeRideCompleted    = "ride_completed"
	NotificationTypeRatingReceived   = "rating_received"
	NotificationTypeSystemAlert      = "system_alert"
	NotificationTypePromotional      = "promotional"
)

// Gender options
const (
	GenderMale   = "male"
	GenderFemale = "female"
	GenderOther  = "other"
)

// Vehicle types
const (
	VehicleTypeSedan      = "sedan"
	VehicleTypeSUV        = "suv"
	VehicleTypeHatchback  = "hatchback"
	VehicleTypeVan        = "van"
	VehicleTypeTruck      = "truck"
	VehicleTypeMotorcycle = "motorcycle"
)

// Document types
const (
	DocumentTypeTripReceipt         = "trip_receipt"
	DocumentTypeBookingConfirmation = "booking_confirmation"
	DocumentTypePaymentInvoice      = "payment_invoice"
)

// File upload types
const (
	FileTypeProfilePhoto = "profile_photo"
	FileTypeCarDocument  = "car_document"
	FileTypeIDDocument   = "id_document"
)

// Cache keys
const (
	CacheKeyUserByID       = "user:%s"
	CacheKeyTripByID       = "trip:%s"
	CacheKeyAvailableTrips = "available_trips:%s"
	CacheKeyUserSessions   = "user_sessions:%s"
	CacheKeyRateLimit      = "rate_limit:%s:%s"
)

// Validation constraints
const (
	MinPasswordLength     = 8
	MaxPasswordLength     = 100
	MinNameLength         = 2
	MaxNameLength         = 50
	MinPhoneLength        = 10
	MaxPhoneLength        = 15
	MaxEmailLength        = 255
	MaxTripNotesLength    = 500
	MaxFeedbackLength     = 1000
	MinTripSeats          = 1
	MaxTripSeats          = 10
	MinTripFare           = 100.00
	MaxTripFare           = 100000.00
	MinAdvanceBookingMins = 30
	MaxAdvanceBookingDays = 30
)

// Business rules
const (
	DefaultCommissionRate   = 0.10 // 10%
	MinimumWalletBalance    = 0.00
	MinimumWithdrawalAmount = 1000.00
	MaximumWithdrawalAmount = 1000000.00
	DailyWithdrawalLimit    = 500000.00
	MaximumActiveTrips      = 5
	MaximumBookingsPerTrip  = 10
	RatingExpiryDays        = 30
)

// Time constants
const (
	DefaultTokenExpiry      = 24 * time.Hour
	RefreshTokenExpiry      = 7 * 24 * time.Hour
	EmailVerificationExpiry = 24 * time.Hour
	PasswordResetExpiry     = 1 * time.Hour
	SessionTimeout          = 30 * time.Minute
	CacheDefaultTTL         = 5 * time.Minute
	RateLimitWindow         = 1 * time.Minute
	CleanupInterval         = 24 * time.Hour
)

// HTTP constants
const (
	DefaultHTTPTimeout = 30 * time.Second
	MaxUploadSize      = 10 * 1024 * 1024 // 10MB
	MaxRequestBodySize = 5 * 1024 * 1024  // 5MB
)

// Pagination constants
const (
	DefaultPageSize   = 20
	MaxPageSize       = 100
	DefaultPageNumber = 1
)

// Security constants
const (
	BcryptCost         = 12
	JWTAlgorithm       = "HS256"
	PasswordSaltLength = 32
	CSRFHeaderName     = "X-CSRF-Token"
	APIKeyHeaderName   = "X-API-Key"
	AuthHeaderName     = "Authorization"
	BearerPrefix       = "Bearer "
)

// Country codes
const (
	CountryCodeNigeria     = "+234"
	CountryCodeGhana       = "+233"
	CountryCodeKenya       = "+254"
	CountryCodeSouthAfrica = "+27"
)

// Currency codes
const (
	CurrencyNGN = "NGN"
	CurrencyUSD = "USD"
	CurrencyEUR = "EUR"
	CurrencyGBP = "GBP"
)

// Payment providers
const (
	PaymentProviderPaystack    = "paystack"
	PaymentProviderFlutterwave = "flutterwave"
	PaymentProviderStripe      = "stripe"
	PaymentProviderRave        = "rave"
)

// OAuth providers
const (
	OAuthProviderGoogle   = "google"
	OAuthProviderFacebook = "facebook"
	OAuthProviderApple    = "apple"
	OAuthProviderTwitter  = "twitter"
)

// Error messages
const (
	ErrInvalidCredentials = "invalid email or password"
	ErrUserNotFound       = "user not found"
	ErrUserAlreadyExists  = "user already exists"
	ErrTripNotFound       = "trip not found"
	ErrBookingNotFound    = "booking not found"
	ErrPaymentNotFound    = "payment not found"
	ErrInsufficientFunds  = "insufficient funds"
	ErrNoSeatsAvailable   = "no seats available"
	ErrUnauthorizedAccess = "unauthorized access"
	ErrInvalidToken       = "invalid token"
	ErrTokenExpired       = "token expired"
	ErrValidationFailed   = "validation failed"
	ErrServiceUnavailable = "service temporarily unavailable"
)

// Success messages
const (
	MsgRegistrationSuccess = "registration successful"
	MsgLoginSuccess        = "login successful"
	MsgLogoutSuccess       = "logout successful"
	MsgTripCreated         = "trip created successfully"
	MsgTripUpdated         = "trip updated successfully"
	MsgTripCancelled       = "trip cancelled successfully"
	MsgBookingCreated      = "booking created successfully"
	MsgBookingConfirmed    = "booking confirmed successfully"
	MsgPaymentSuccess      = "payment successful"
	MsgProfileUpdated      = "profile updated successfully"
	MsgPasswordChanged     = "password changed successfully"
	MsgEmailSent           = "email sent successfully"
)

// Email templates
const (
	EmailTemplateWelcome          = "welcome"
	EmailTemplateVerifyEmail      = "verify_email"
	EmailTemplatePasswordReset    = "password_reset"
	EmailTemplateBookingConfirmed = "booking_confirmed"
	EmailTemplateTripReminder     = "trip_reminder"
	EmailTemplatePaymentReceipt   = "payment_receipt"
	EmailTemplateRatingReminder   = "rating_reminder"
)

// SMS templates
const (
	SMSTemplateOTP              = "otp"
	SMSTemplateBookingConfirmed = "booking_confirmed"
	SMSTemplateTripReminder     = "trip_reminder"
	SMSTemplatePaymentSuccess   = "payment_success"
)

// Push notification templates
const (
	PushTemplateNewBooking      = "new_booking"
	PushTemplateTripStarting    = "trip_starting"
	PushTemplatePaymentReceived = "payment_received"
	PushTemplateRatingReceived  = "rating_received"
)

// Feature flags
var (
	Features = struct {
		EnableSocialLogin       bool
		EnableTwoFactorAuth     bool
		EnableBiometricAuth     bool
		EnableVoiceVerification bool
		EnableFaceRecognition   bool
		EnableRealTimeTracking  bool
		EnableGroupBookings     bool
		EnableSplitPayments     bool
		EnableLoyaltyProgram    bool
		EnableReferralProgram   bool
	}{
		EnableSocialLogin:       true,
		EnableTwoFactorAuth:     false,
		EnableBiometricAuth:     false,
		EnableVoiceVerification: false,
		EnableFaceRecognition:   false,
		EnableRealTimeTracking:  true,
		EnableGroupBookings:     true,
		EnableSplitPayments:     false,
		EnableLoyaltyProgram:    false,
		EnableReferralProgram:   true,
	}
)

// API version
const (
	APIVersionV1 = "v1"
	APIVersionV2 = "v2"
	APIVersionV3 = "v3"
)

// API endpoints
const (
	APIPrefix        = "/api"
	APIV1Prefix      = "/api/v1"
	AuthEndpoint     = "/auth"
	TripsEndpoint    = "/trips"
	BookingsEndpoint = "/bookings"
	PaymentsEndpoint = "/payments"
	UsersEndpoint    = "/users"
	RatingsEndpoint  = "/ratings"
	WebhooksEndpoint = "/webhooks"
	AdminEndpoint    = "/admin"
	HealthEndpoint   = "/health"
	MetricsEndpoint  = "/metrics"
	DocsEndpoint     = "/docs"
	SwaggerEndpoint  = "/swagger"
)

// Default values
var (
	DefaultCarFeatures = map[string]bool{
		"ac":            true,
		"music_system":  true,
		"wifi":          false,
		"charging_port": true,
		"bluetooth":     true,
		"gps":           true,
	}

	SupportedFileTypes = []string{
		"image/jpeg",
		"image/png",
		"image/gif",
		"application/pdf",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	}

	SupportedCurrencies = []string{
		CurrencyNGN,
		CurrencyUSD,
		CurrencyEUR,
		CurrencyGBP,
	}

	SupportedLanguages = []string{
		"en",
		"fr",
		"yo",
		"ha",
		"ig",
	}
)

// Audit log actions
const (
	AuditActionLogin          = "login"
	AuditActionLogout         = "logout"
	AuditActionRegister       = "register"
	AuditActionCreateTrip     = "create_trip"
	AuditActionUpdateTrip     = "update_trip"
	AuditActionCancelTrip     = "cancel_trip"
	AuditActionBookTrip       = "book_trip"
	AuditActionCancelBooking  = "cancel_booking"
	AuditActionProcessPayment = "process_payment"
	AuditActionWithdrawFunds  = "withdraw_funds"
	AuditActionUpdateProfile  = "update_profile"
	AuditActionUploadDocument = "upload_document"
	AuditActionRateTrip       = "rate_trip"
)

// System events
const (
	EventUserRegistered   = "user.registered"
	EventUserLoggedIn     = "user.logged_in"
	EventUserLoggedOut    = "user.logged_out"
	EventTripCreated      = "trip.created"
	EventTripUpdated      = "trip.updated"
	EventTripCancelled    = "trip.cancelled"
	EventBookingCreated   = "booking.created"
	EventBookingConfirmed = "booking.confirmed"
	EventBookingCancelled = "booking.cancelled"
	EventPaymentProcessed = "payment.processed"
	EventPaymentFailed    = "payment.failed"
	EventRideStarted      = "ride.started"
	EventRideCompleted    = "ride.completed"
	EventRatingSubmitted  = "rating.submitted"
	EventWalletFunded     = "wallet.funded"
	EventFundsWithdrawn   = "funds.withdrawn"
)

// Queue names
const (
	QueueEmailNotifications = "email_notifications"
	QueueSMSNotifications   = "sms_notifications"
	QueuePushNotifications  = "push_notifications"
	QueuePaymentProcessing  = "payment_processing"
	QueueTripReminders      = "trip_reminders"
	QueueRatingReminders    = "rating_reminders"
	QueueDocumentGeneration = "document_generation"
	QueueAuditLogs          = "audit_logs"
)

// Job names
const (
	JobSendWelcomeEmail        = "send_welcome_email"
	JobSendVerificationEmail   = "send_verification_email"
	JobSendPasswordResetEmail  = "send_password_reset_email"
	JobSendBookingConfirmation = "send_booking_confirmation"
	JobSendTripReminder        = "send_trip_reminder"
	JobSendRatingReminder      = "send_rating_reminder"
	JobGenerateReceiptPDF      = "generate_receipt_pdf"
	JobProcessPaymentWebhook   = "process_payment_webhook"
	JobCleanupExpiredTokens    = "cleanup_expired_tokens"
	JobBackupDatabase          = "backup_database"
)

// Cache TTLs
const (
	CacheTTLShort  = 5 * time.Minute
	CacheTTLMedium = 30 * time.Minute
	CacheTTLLong   = 2 * time.Hour
	CacheTTLDay    = 24 * time.Hour
	CacheTTLWeek   = 7 * 24 * time.Hour
)
