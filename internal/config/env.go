package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// EnvLoader handles environment variable loading and validation
type EnvLoader struct {
	envFile string
	loaded  bool
}

// NewEnvloader creates a new environment loader
// @param envFile is a path to the .env file
func NewEnvLoader(envFile string) *EnvLoader {
	return &EnvLoader{
		envFile: envFile,
		loaded:  false,
	}
}

// Load loads environment varibles from file and system
func (l *EnvLoader) Load() error {

	// Check if .evn file exists
	if _, err := os.Stat(l.envFile); err == nil {
		if err := godotenv.Load(l.envFile); err != nil {
			return err
		}
		l.loaded = true
	}

	// Always load from system environment as fallback
	return nil
}

// IsLoaded returns true if environment was loaded from file
func (l *EnvLoader) IsLoaded() bool {
	return l.loaded
}

// GetEnv returns environment variable with fallback
func GetEnv(key, defaultValue string) string {

	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue

}

// GetEnvInt returns environment variable as integer with fallback
func GetEnvInt(key string, defaultValue int) int {

	if value := os.Getenv(key); value != "" {

		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}

	}

	return defaultValue

}

// GetEnvBool returns environment variable as boolean with fallback
func GetEnvBool(key string, defaultValue bool) bool {

	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue

}

// GetEnvDuration returns environment variable as duration with fallback
func GetEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// GetEnvSlice returns environment variable as string slice with fallback
func GetEnvSlice(key string, defaultValue []string, separator string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, separator)
	}
	return defaultValue
}

// GetEnvMap returns environment variable as map with fallback
func GetEnvMap(key string, defaultValue map[string]string, separator, pairSeparator string) map[string]string {
	if value := os.Getenv(key); value != "" {
		pairs := strings.Split(value, separator)
		result := make(map[string]string)
		for _, pair := range pairs {
			kv := strings.Split(pair, pairSeparator)
			if len(kv) == 2 {
				result[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
			}
		}
		return result
	}
	return defaultValue
}

// RequiredEnv returns environment variable or panics if not found
func RequiredEnv(key string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	panic("Required environment variable not set: " + key)
}

// RequiredEnvInt returns environment variable as integer or panics
func RequiredEnvInt(key string) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
		panic("Environment variable is not a valid integer: " + key)
	}
	panic("Required environment variable not set: " + key)
}

// ValidateEnv validates required environment variables
func ValidateEnv(required []string) error {
	var missing []string

	for _, key := range required {
		if os.Getenv(key) == "" {
			missing = append(missing, key)
		}
	}

	if len(missing) > 0 {
		return &EnvValidationError{
			MissingVariables: missing,
		}
	}

	return nil
}

// EnvValidationError represents environment validation error
type EnvValidationError struct {
	MissingVariables []string
}

func (e *EnvValidationError) Error() string {
	return "Missing required environment variables: " + strings.Join(e.MissingVariables, ", ")
}

// Environment-specific settings
type EnvironmentSettings struct {
	IsProduction  bool
	IsStaging     bool
	IsDevelopment bool
	Name          string
}

// GetEnvironmentSettings returns environment-specific settings
func GetEnvironmentSettings() EnvironmentSettings {
	env := GetEnv("APP_ENV", "development")

	return EnvironmentSettings{
		IsProduction:  env == "production",
		IsStaging:     env == "staging",
		IsDevelopment: env == "development",
		Name:          env,
	}
}

// IsProduction returns true if running in production
func IsProduction() bool {
	return GetEnv("APP_ENV", "development") == "production"
}

// IsDevelopment returns true if running in development
func IsDevelopment() bool {
	return GetEnv("APP_ENV", "development") == "development"
}

// IsStaging returns true if running in staging
func IsStaging() bool {
	return GetEnv("APP_ENV", "development") == "staging"
}

// GetAppName returns application version from environment
func GetAppName() string {
	return GetEnv("APP_NAME", "Fare")
}

// GetAppVersion returns application version from environment
func GetAppVersion() string {
	return GetEnv("APP_VERSION", "1.0.0")
}

// GetPort returns port from environment
func GetPort() string {
	return GetEnv("PORT", "8080")
}

// GetBaseURL returns base URL from environment
func GetBaseURL() string {
	return GetEnv("BASE_URL", "http://localhost:8080")
}

// GetFrontendURL returns frontend URL from environment
func GetFrontendURL() string {
	return GetEnv("FRONTEND_URL", "http://localhost:3000")
}

// SetupEnvironment initializes the environment
func SetupEnvironment(envFile string) error {
	loader := NewEnvLoader(envFile)

	if err := loader.Load(); err != nil {
		return err
	}

	// Validate required environment variables in production
	if IsProduction() {
		if err := ValidateEnv(RequiredProdEnvVars); err != nil {
			return err
		}
	}

	return nil
}

// Environment variable prefixes
const (
	EnvPrefixApp      = "APP_"
	EnvPrefixDB       = "DB_"
	EnvPrefixRedis    = "REDIS_"
	EnvPrefixJWT      = "JWT_"
	EnvPrefixPaystack = "PAYSTACK_"
	EnvPrefixSMTP     = "SMTP_"
	EnvPrefixAWS      = "AWS_"
	EnvPrefixGoogle   = "GOOGLE_"
	EnvPrefixFacebook = "FACEBOOK_"
	EnvPrefixFirebase = "FIREBASE_"
	EnvPrefixSecurity = "SECURITY_"
	EnvPrefixFeatures = "FEATURES_"
)

// Required environment variables for production
var RequiredProdEnvVars = []string{
	"JWT_SECRET",
	"PAYSTACK_SECRET_KEY",
	"DB_HOST",
	"DB_USER",
	"DB_PASSWORD",
	"DB_NAME",
	"REDIS_HOST",
}

// List of all environment variables
var AllEnvVars = []string{
	// Application
	"APP_ENV",
	"APP_NAME",
	"APP_VERSION",
	"PORT",
	"ENABLE_SSL",
	"SSL_CERT",
	"SSL_KEY",
	"BASE_URL",
	"FRONTEND_URL",
	"ADMIN_EMAIL",
	"SUPPORT_EMAIL",
	"TIMEZONE",
	"DEBUG",

	// Database
	"DB_HOST",
	"DB_PORT",
	"DB_USER",
	"DB_PASSWORD",
	"DB_NAME",
	"DB_SSL_MODE",
	"DB_MAX_CONNS",
	"DB_MAX_IDLE_CONNS",
	"DB_CONN_LIFETIME",
	"DB_LOG_QUERIES",
	"DB_AUTO_MIGRATE",

	// Redis
	"REDIS_HOST",
	"REDIS_PORT",
	"REDIS_PASSWORD",
	"REDIS_DB",
	"REDIS_POOL_SIZE",
	"REDIS_MIN_IDLE_CONNS",
	"REDIS_DIAL_TIMEOUT",
	"REDIS_READ_TIMEOUT",
	"REDIS_WRITE_TIMEOUT",
	"REDIS_POOL_TIMEOUT",

	// JWT
	"JWT_SECRET",
	"JWT_ACCESS_EXPIRY",
	"JWT_REFRESH_EXPIRY",
	"JWT_ISSUER",
	"JWT_AUDIENCE",

	// Paystack
	"PAYSTACK_SECRET_KEY",
	"PAYSTACK_PUBLIC_KEY",
	"PAYSTACK_CALLBACK_URL",
	"PAYSTACK_WEBHOOK_SECRET",

	// Server
	"SERVER_READ_TIMEOUT",
	"SERVER_WRITE_TIMEOUT",
	"SERVER_IDLE_TIMEOUT",
	"SERVER_SHUTDOWN_TIMEOUT",
	"SERVER_MAX_HEADER_BYTES",
	"SERVER_TRUSTED_PROXIES",

	// Logging
	"LOG_LEVEL",
	"LOG_FORMAT",
	"LOG_OUTPUT",
	"LOG_FILE_PATH",
	"LOG_MAX_SIZE_MB",
	"LOG_MAX_BACKUPS",
	"LOG_MAX_AGE_DAYS",
	"LOG_COMPRESS",
	"LOG_ENABLE_CALLER",

	// Rate limiting
	"RATE_LIMIT_ENABLED",
	"RATE_LIMIT_REQUESTS_PER_SECOND",
	"RATE_LIMIT_BURST",
	"RATE_LIMIT_TRUSTED_IPS",
	"RATE_LIMIT_SKIP_PATHS",

	// Email
	"EMAIL_PROVIDER",
	"SMTP_HOST",
	"SMTP_PORT",
	"SMTP_USER",
	"SMTP_PASSWORD",
	"SMTP_SENDER",
	"SMTP_TLS",
	"SMTP_TIMEOUT",

	// AWS
	"AWS_ACCESS_KEY_ID",
	"AWS_SECRET_ACCESS_KEY",
	"AWS_REGION",
	"AWS_S3_BUCKET",
	"AWS_S3_ENDPOINT",
	"AWS_S3_PRESIGN_EXPIRY",
	"AWS_S3_PUBLIC_URL",

	// OAuth
	"GOOGLE_CLIENT_ID",
	"GOOGLE_CLIENT_SECRET",
	"GOOGLE_REDIRECT_URL",
	"FACEBOOK_CLIENT_ID",
	"FACEBOOK_CLIENT_SECRET",
	"FACEBOOK_REDIRECT_URL",

	// Firebase
	"FIREBASE_PROJECT_ID",
	"FIREBASE_PRIVATE_KEY",
	"FIREBASE_CLIENT_EMAIL",
	"FIREBASE_DATABASE_URL",
	"FIREBASE_STORAGE_BUCKET",

	// Security
	"SECURITY_PASSWORD_MIN_LENGTH",
	"SECURITY_PASSWORD_REQUIRE_UPPER",
	"SECURITY_PASSWORD_REQUIRE_LOWER",
	"SECURITY_PASSWORD_REQUIRE_NUMBER",
	"SECURITY_PASSWORD_REQUIRE_SPECIAL",
	"SECURITY_MAX_LOGIN_ATTEMPTS",
	"SECURITY_LOGIN_LOCKOUT_DURATION",
	"CORS_ALLOWED_ORIGINS",
	"CORS_ALLOWED_METHODS",
	"CORS_ALLOWED_HEADERS",
	"CSRF_ENABLED",
	"CSRF_SECRET",

	// Features
	"FEATURES_ENABLE_WEBSOCKET",
	"FEATURES_ENABLE_PUSH_NOTIFICATIONS",
	"FEATURES_ENABLE_EMAIL_VERIFICATION",
	"FEATURES_ENABLE_SMS_SENDING",
	"FEATURES_ENABLE_PDF_GENERATION",
	"FEATURES_ENABLE_AUDIT_LOGGING",
	"FEATURES_ENABLE_RATE_LIMITING",
	"FEATURES_ENABLE_MAINTENANCE_MODE",
}
