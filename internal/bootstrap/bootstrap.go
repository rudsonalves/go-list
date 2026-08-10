package bootstrap

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	EnvDevelopment = "dev"
	EnvStaging     = "stag"
	EnvProduction  = "prod"
	EnvTest        = "test"
)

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

	dbURL := os.Getenv("DATABASE_URL")
	dbMaxOpenConns, err := envInt("DB_MAX_OPEN_CONNS", 10)
	if err != nil {
		return Config{}, err
	}
	dbMaxIdleConns, err := envInt("DB_MAX_IDLE_CONNS", 5)
	if err != nil {
		return Config{}, err
	}
	dbConnMaxIdleTime, err := envTime("DB_CONN_MAX_IDLE_TIME_SECONDS", 300)
	if err != nil {
		return Config{}, err
	}
	dbConnMaxLifetime, err := envTime("DB_CONN_MAX_LIFETIME_SECONDS", 1800)
	if err != nil {
		return Config{}, err
	}

	secret, err := base64.StdEncoding.DecodeString(
		os.Getenv("JWT_SECRET_BASE64"),
	)
	if err != nil {
		return Config{}, fmt.Errorf(
			"decode JWT secret: %w",
			err,
		)
	}
	accessTTL, err := envTime("JWT_ACCESS_TTL_SECONDS", 900)
	if err != nil {
		return Config{}, err
	}
	clientIDs := strings.Split(os.Getenv("JWT_CLIENT_IDS"), ",")
	for i := range clientIDs {
		clientIDs[i] = strings.TrimSpace(clientIDs[i])
	}

	refreshTTL, err := envTime("JWT_REFRESH_TTL_SECONDS", 2*24*60*60)
	if err != nil {
		return Config{}, err
	}
	shutdownTimeout, err := envTime(
		"SHUTDOWN_TIMEOUT_SECONDS",
		10,
	)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Environment:     env,
		Port:            envOrDefault("PORT", "8080"),
		ReadTimeout:     readTimeout,
		ShutdownTimeout: shutdownTimeout,
		AllowedOrigin:   envOrDefault("ALLOWED_ORIGIN", allowedOriginDefault),
		Debug:           debug,
		Database: DBConfig{
			URL:             dbURL,
			MaxOpenConns:    dbMaxOpenConns,
			MaxIdleConns:    dbMaxIdleConns,
			ConnMaxIdleTime: dbConnMaxIdleTime,
			ConnMaxLifetime: dbConnMaxLifetime,
		},
		JWT: JWTConfig{
			Secret:     secret,
			Issuer:     os.Getenv("JWT_ISSUER"),
			Audience:   os.Getenv("JWT_AUDIENCE"),
			ClientIDs:  clientIDs,
			AccessTTL:  accessTTL,
			RefreshTTL: refreshTTL,
		},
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
