package config

import (
	"errors"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App       AppConfig
	Server    ServerConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	JWT       JWTConfig
	Paystack  PaystackConfig
	Logging   LoggingConfig
	RateLimit RateLimitConfig
}

type AppConfig struct {
	Environment string
	Name        string
	Version     string
	Port        string
	EnableSSL   bool
	SSLCert     string
	SSLKey      string
}

type ServerConfig struct {
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
	MaxConns int
	MaxIdle  int
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type JWTConfig struct {
	SecretKey     string
	Expiry        time.Duration
	RefreshExpiry time.Duration
}

type PaystackConfig struct {
	SecretKey   string
	PublicKey   string
	CallbackURL string
}

type LoggingConfig struct {
	Level  string
	Format string
}

type RateLimitConfig struct {
	RequestsPerSecond int
	Burst             int
}

func (c *Config) Validate() error {

	if c.App.Environment == "production" {
		if c.JWT.SecretKey == "" {
			return errors.New("JWT_SECRET is required")
		}
		if c.Database.Password == "" {
			return errors.New("DB_PASSWORD is required")
		}
	}
	return nil
}

// Helper functions
func getString(key, defaultValue string) string {
	if !viper.IsSet(key) {
		return defaultValue
	}
	return viper.GetString(key)
}

func getInt(key string, defaultValue int) int {
	if !viper.IsSet(key) {
		return defaultValue
	}
	return viper.GetInt(key)
}

func getBool(key string, defaultValue bool) bool {
	if !viper.IsSet(key) {
		return defaultValue
	}
	return viper.GetBool(key)
}

func getDuration(key string, defaultValue time.Duration) time.Duration {
	if !viper.IsSet(key) {
		return defaultValue
	}
	return viper.GetDuration(key)
}

// Load loads configuration from environment variables
func Load() (*Config, error) {

	viper.SetConfigFile(".env")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	viper.AutomaticEnv()

	cfg := &Config{
		App: AppConfig{
			Environment: getString("APP_ENV", "development"),
			Name:        getString("APP_NAME", "Fare"),
			Version:     getString("APP_VERSION", "1.0.0"),
			Port:        getString("PORT", "8080"),
			EnableSSL:   getBool("ENABLE_SSL", false),
			SSLCert:     getString("SSL_CERT", ""),
			SSLKey:      getString("SSL_KEY", ""),
		},

		Server: ServerConfig{
			ReadTimeout:  getDuration("READ_TIMEOUT", 15*time.Second),
			WriteTimeout: getDuration("WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:  getDuration("IDLE_TIMEOUT", time.Second),
		},

		Database: DatabaseConfig{
			Host:     getString("DB_HOST", "localhost"),
			Port:     getString("DB_PORT", "5432"),
			User:     getString("DB_USER", "postgres"),
			Password: getString("DB_PASSWORD", "password"),
			Name:     getString("DB_NAME", "fare"),
			SSLMode:  getString("DB_SSL_MODE", "disable"),
			MaxConns: getInt("DB_MAX_CONNS", 20),
			MaxIdle:  getInt("DB_MAX_IDLE", 5),
		},

		Redis: RedisConfig{
			Host:     getString("REDIS_HOST", "localhost"),
			Port:     getString("REDIS_PORT", "6379"),
			Password: getString("REDIS_PASSWORD", ""),
			DB:       getInt("REDIS_DB", 0),
		},

		JWT: JWTConfig{
			SecretKey:     getString("JWT_SECRET", "my_secret_key"),
			Expiry:        getDuration("JWT_EXPIRY", 24*time.Hour),
			RefreshExpiry: getDuration("JWT_REFRESH_EXPIRY", 7*24*time.Hour),
		},

		Paystack: PaystackConfig{
			SecretKey:   getString("PAYSTACK_SECRET_KEY", ""),
			PublicKey:   getString("PAYSTACK_PUBLIC_KEY", ""),
			CallbackURL: getString("PAYSTACK_CALLBACK_URL", "https://api.fare.com/webhooks/paystack"),
		},

		Logging: LoggingConfig{
			Level:  getString("LOG_LEVEL", "info"),
			Format: getString("LOG_FORMAT", "json"),
		},

		RateLimit: RateLimitConfig{
			RequestsPerSecond: getInt("RATE_LIMIT_RPS", 100),
			Burst:             getInt("RATE_LIMIT_BURST", 50),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil

}
