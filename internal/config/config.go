package config

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"

	"warehouse-worker-api/internal/retry"
)

type Database struct {
	Host                 string        `env:"POSTGRES_HOST" env-required:"true" validate:"required"`
	Port                 string        `env:"POSTGRES_PORT" env-required:"true" validate:"required,number"`
	User                 string        `env:"POSTGRES_USER" env-required:"true" validate:"required"`
	Password             string        `env:"POSTGRES_PASSWORD" env-required:"true" validate:"required"`
	DBName               string        `env:"POSTGRES_DB" env-required:"true" validate:"required"`
	MaxConnectionRetries int           `env:"DB_MAX_CONNECTION_RETRIES" env-default:"5"`
	RetryDelay           time.Duration `env:"DB_RETRY_DELAY" env-default:"500ms"`
	RetryBackoff         float64       `env:"DB_RETRY_BACKOFF" env-default:"2.0"`
	ConnectionTimeout    time.Duration `env:"DB_CONNECTION_TIMEOUT" env-default:"10s"`
}

type ServerConfig struct {
	ReadTimeout  time.Duration `env:"SERVER_READ_TIMEOUT" env-default:"10s"`
	WriteTimeout time.Duration `env:"SERVER_WRITE_TIMEOUT" env-default:"10s"`
	IdleTimeout  time.Duration `env:"SERVER_IDLE_TIMEOUT" env-default:"30s"`
}

type AuthConfig struct {
	JWTSecret       string        `env:"JWT_SECRET" env-default:"dev-secret-change-me"`
	TokenTTL        time.Duration `env:"JWT_TTL" env-default:"24h"`
	InitialAdmin    string        `env:"INITIAL_ADMIN_USERNAME" env-default:"admin"`
	InitialPassword string        `env:"INITIAL_ADMIN_PASSWORD" env-default:"admin123"`
}

type Config struct {
	Port            string `env:"PORT" env-default:"7920" validate:"required,number"`
	Environment     string `env:"ENVIRONMENT" env-default:"development"`
	Database        Database
	Server          ServerConfig
	Auth            AuthConfig
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" env-default:"10s"`
}

var validate = validator.New()

func Load() (*Config, error) {
	_ = godotenv.Load()

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("read environment variables: %w", err)
	}
	if err := validate.Struct(cfg); err != nil {
		return nil, fmt.Errorf("config validation: %w", err)
	}
	return &cfg, nil
}

func (c *Config) DatabaseURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.Database.User,
		c.Database.Password,
		c.Database.Host,
		c.Database.Port,
		c.Database.DBName,
	)
}

func (c *Config) RetryStrategy() retry.Strategy {
	return retry.Strategy{
		Attempts: c.Database.MaxConnectionRetries,
		Delay:    c.Database.RetryDelay,
		Backoff:  c.Database.RetryBackoff,
	}
}
