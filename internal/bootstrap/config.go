package bootstrap

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type JWTConfig struct {
	Secret     []byte
	Issuer     string
	Audience   string
	ClientIDs  []string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func (c JWTConfig) validate() error {
	if len(c.Secret) < 32 {
		return errors.New("JWT secret must be at least 32 bytes long")
	}
	if c.Issuer == "" {
		return errors.New("JWT issuer is required")
	}
	if c.Audience == "" {
		return errors.New("JWT audience is required")
	}
	if c.AccessTTL <= 0 {
		return errors.New("JWT access TTL must be greater than zero")
	}
	if len(c.ClientIDs) == 0 {
		return errors.New("JWT client IDs must be specified")
	}

	seen := make(map[string]struct{}, len(c.ClientIDs))
	for _, clientID := range c.ClientIDs {
		normalized := strings.TrimSpace(clientID)
		if normalized == "" {
			return errors.New("JWT client IDs can't contain empty values")
		}
		if _, exists := seen[normalized]; exists {
			return fmt.Errorf("duplicate JWT client ID: %q", normalized)
		}
		seen[normalized] = struct{}{}
	}

	return nil
}

type DBConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxIdleTime time.Duration
	ConnMaxLifetime time.Duration
}

type Config struct {
	Environment     string
	Port            string
	AllowedOrigin   string
	ReadTimeout     time.Duration
	ShutdownTimeout time.Duration
	Debug           bool
	Database        DBConfig
	JWT             JWTConfig
}

func (c Config) Addr() string {
	return ":" + c.Port
}

func (c Config) validate() error {
	if c.Port == "" {
		return errors.New("port can't be empty")
	}

	port, err := strconv.Atoi(c.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid port %q: expected a number between 1 and 65535", c.Port)
	}

	switch c.Environment {
	case EnvDevelopment, EnvStaging, EnvProduction, EnvTest:
	default:
		return fmt.Errorf("invalid environment %q", c.Environment)
	}

	if c.ReadTimeout <= 0 {
		return errors.New("read timeout must be greater than zero")
	}

	if c.AllowedOrigin == "" {
		return errors.New("allowed origin is required")
	}

	if (c.Environment == EnvStaging || c.Environment == EnvProduction) &&
		c.AllowedOrigin == "http://localhost:5173" {
		return fmt.Errorf(
			"allowed origin %q is invalid for environment %q",
			c.AllowedOrigin,
			c.Environment,
		)
	}

	if err := c.JWT.validate(); err != nil {
		return fmt.Errorf("JWT config validation: %w", err)
	}

	if c.JWT.RefreshTTL <= 0 {
		return errors.New(
			"JWT refresh TTL must be greater than zero",
		)
	}

	if c.ShutdownTimeout <= 0 {
		return errors.New(
			"shutdown timeout must be greater than zero",
		)
	}

	return c.Database.validate()
}

func (c DBConfig) validate() error {
	if c.URL == "" {
		return errors.New("database URL is required")
	}

	if c.MaxOpenConns < 1 {
		return errors.New("database max open connections must be greater than zero")
	}

	if c.MaxIdleConns < 0 {
		return errors.New("database max idle connections can't be negative")
	}

	if c.MaxIdleConns > c.MaxOpenConns {
		return errors.New("database max idle connections can't exceed max open connections")
	}

	if c.ConnMaxIdleTime <= 0 {
		return errors.New("database max idle time must be greater than zero")
	}

	if c.ConnMaxLifetime <= 0 {
		return errors.New("database max lifetime must be greater than zero")
	}

	return nil
}
