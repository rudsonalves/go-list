package bootstrap

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

type DBConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxIdleTime time.Duration
	ConnMaxLifetime time.Duration
}

type Config struct {
	Environment   string
	Port          string
	AllowedOrigin string
	ReadTimeout   time.Duration
	Debug         bool
	Database      DBConfig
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
