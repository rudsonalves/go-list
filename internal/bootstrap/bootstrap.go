package bootstrap

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment   string
	Port          string
	AllowedOrigin string
	ReadTimeout   time.Duration
	Debug         bool
}

const (
	EnvDevelopment = "dev"
	EnvStaging     = "stag"
	EnvProduction  = "prod"
	EnvTest        = "test"
)

func (c Config) Addr() string {
	return ":" + c.Port
}

func LoadConfig(opt Options) (Config, error) {
	if opt.Environment == "" {
		return Config{}, errors.New("environment option is required")
	}

	if opt.EnvFile == "" {
		return Config{}, errors.New("environment file option is required")
	}

	if err := godotenv.Load(opt.EnvFile); err != nil {
		return Config{}, fmt.Errorf(
			"load environment file %q: %w",
			opt.EnvFile,
			err,
		)
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		return Config{}, errors.New("APP_ENV is required")
	}

	if env != opt.Environment {
		return Config{}, fmt.Errorf(
			"environment mismatch: selected %q, APP_ENV is %q",
			opt.Environment,
			env,
		)
	}

	allowedOriginDefault := ""

	if env == EnvDevelopment || env == EnvTest {
		allowedOriginDefault = "http://localhost:5173"
	}

	debug, err := envBool("DEBUG", env == EnvDevelopment)
	if err != nil {
		return Config{}, err
	}

	if opt.Debug {
		debug = true
	}

	readTimeout, err := envTime("READ_TIMEOUT_SECONDS", 5)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Environment:   env,
		Port:          envOrDefault("PORT", "8080"),
		ReadTimeout:   readTimeout,
		AllowedOrigin: envOrDefault("ALLOWED_ORIGIN", allowedOriginDefault),
		Debug:         debug,
	}

	return cfg, cfg.validate()
}

func envTime(key string, fallback int) (time.Duration, error) {
	value, err := envInt(key, fallback)
	if err != nil {
		return 0, err
	}

	return time.Duration(value) * time.Second, nil
}

func envOrDefault(key string, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	return value
}

func envInt(key string, fallback int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}

	return intValue, nil
}

func envBool(key string, fallback bool) (bool, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean: %w", key, err)
	}

	return boolValue, nil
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

	return nil
}
