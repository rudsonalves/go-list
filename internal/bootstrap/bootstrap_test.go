package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// --- Config.validate() ---

func TestConfig_validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			cfg: Config{
				Environment:   "dev",
				Port:          "8080",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   5 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "empty port",
			cfg: Config{
				Environment:   "dev",
				Port:          "",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   5 * time.Second,
			},
			wantErr: true,
			errMsg:  "port can't be empty",
		},
		{
			name: "non-numeric port",
			cfg: Config{
				Environment:   "dev",
				Port:          "http",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   5 * time.Second,
			},
			wantErr: true,
			errMsg:  "invalid port \"http\": expected a number between 1 and 65535",
		},
		{
			name: "port below range",
			cfg: Config{
				Environment:   "dev",
				Port:          "0",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   5 * time.Second,
			},
			wantErr: true,
			errMsg:  "invalid port \"0\": expected a number between 1 and 65535",
		},
		{
			name: "port above range",
			cfg: Config{
				Environment:   "dev",
				Port:          "65536",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   5 * time.Second,
			},
			wantErr: true,
			errMsg:  "invalid port \"65536\": expected a number between 1 and 65535",
		},
		{
			name: "invalid environment",
			cfg: Config{
				Environment:   "production",
				Port:          "8080",
				AllowedOrigin: "https://example.com",
				ReadTimeout:   5 * time.Second,
			},
			wantErr: true,
			errMsg:  "invalid environment \"production\"",
		},
		{
			name: "zero read timeout",
			cfg: Config{
				Environment:   "dev",
				Port:          "8080",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   0,
			},
			wantErr: true,
			errMsg:  "read timeout must be greater than zero",
		},
		{
			name: "negative read timeout",
			cfg: Config{
				Environment:   "dev",
				Port:          "8080",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   -1 * time.Second,
			},
			wantErr: true,
			errMsg:  "read timeout must be greater than zero",
		},
		{
			name: "empty allowed origin",
			cfg: Config{
				Environment:   "prod",
				Port:          "8080",
				AllowedOrigin: "",
				ReadTimeout:   5 * time.Second,
			},
			wantErr: true,
			errMsg:  "allowed origin is required",
		},
		{
			name: "prod with local allowed origin",
			cfg: Config{
				Environment:   "prod",
				Port:          "8080",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   5 * time.Second,
			},
			wantErr: true,
			errMsg:  "allowed origin \"http://localhost:5173\" is invalid for environment \"prod\"",
		},
		{
			name: "staging with local allowed origin",
			cfg: Config{
				Environment:   "stag",
				Port:          "8080",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   5 * time.Second,
			},
			wantErr: true,
			errMsg:  "allowed origin \"http://localhost:5173\" is invalid for environment \"stag\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr = %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err.Error() != tt.errMsg {
				t.Errorf("validate() error message = %q, want %q", err.Error(), tt.errMsg)
			}
		})
	}
}

// --- Config.Addr() ---

func TestConfig_Addr(t *testing.T) {
	tests := []struct {
		name string
		port string
		want string
	}{
		{"standard port", "8080", ":8080"},
		{"port 80", "80", ":80"},
		{"port 443", "443", ":443"},
		{"empty port", "", ":"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{Port: tt.port}
			if got := cfg.Addr(); got != tt.want {
				t.Errorf("Addr() = %q, want %q", got, tt.want)
			}
		})
	}
}

// --- envOrDefault ---

func TestEnvOrDefault(t *testing.T) {
	const key = "TEST_ENV_OR_DEFAULT"

	t.Run("returns env value when set", func(t *testing.T) {
		t.Setenv(key, "value-from-env")
		got := envOrDefault(key, "fallback")
		if got != "value-from-env" {
			t.Errorf("envOrDefault() = %q, want %q", got, "value-from-env")
		}
	})

	t.Run("returns fallback when not set", func(t *testing.T) {
		os.Unsetenv(key)
		got := envOrDefault(key, "fallback")
		if got != "fallback" {
			t.Errorf("envOrDefault() = %q, want %q", got, "fallback")
		}
	})

	t.Run("returns empty string when set to empty", func(t *testing.T) {
		t.Setenv(key, "")
		got := envOrDefault(key, "fallback")
		if got != "" {
			t.Errorf("envOrDefault() = %q, want empty string", got)
		}
	})
}

// --- envIntOrDefault ---

func TestEnvIntOrDefault(t *testing.T) {
	const key = "TEST_ENV_INT_OR_DEFAULT"

	t.Run("returns int when valid", func(t *testing.T) {
		t.Setenv(key, "42")
		got, err := envInt(key, 0)
		if err != nil {
			t.Fatalf("envInt() unexpected error: %v", err)
		}
		if got != 42 {
			t.Errorf("envIntOrDefault() = %d, want 42", got)
		}
	})

	t.Run("returns fallback when not set", func(t *testing.T) {
		os.Unsetenv(key)
		got, err := envInt(key, 99)
		if err != nil {
			t.Fatalf("envInt() unexpected error: %v", err)
		}
		if got != 99 {
			t.Errorf("envIntOrDefault() = %d, want 99", got)
		}
	})

	t.Run("returns error when value is not an integer", func(t *testing.T) {
		t.Setenv(key, "not-a-number")
		if _, err := envInt(key, 10); err == nil {
			t.Error("envInt() expected error, got nil")
		}
	})

	t.Run("returns error when value is float", func(t *testing.T) {
		t.Setenv(key, "3.14")
		if _, err := envInt(key, 5); err == nil {
			t.Error("envInt() expected error, got nil")
		}
	})

	t.Run("handles zero correctly", func(t *testing.T) {
		t.Setenv(key, "0")
		got, err := envInt(key, 99)
		if err != nil {
			t.Fatalf("envInt() unexpected error: %v", err)
		}
		if got != 0 {
			t.Errorf("envIntOrDefault() = %d, want 0", got)
		}
	})

	t.Run("handles negative value", func(t *testing.T) {
		t.Setenv(key, "-5")
		got, err := envInt(key, 99)
		if err != nil {
			t.Fatalf("envInt() unexpected error: %v", err)
		}
		if got != -5 {
			t.Errorf("envIntOrDefault() = %d, want -5", got)
		}
	})
}

// --- envBoolOrDefault ---

func TestEnvBoolOrDefault(t *testing.T) {
	const key = "TEST_ENV_BOOL_OR_DEFAULT"

	trueCases := []string{"true", "True", "TRUE", "1", "t", "T"}
	falseCases := []string{"false", "False", "FALSE", "0", "f", "F"}

	for _, val := range trueCases {
		val := val
		t.Run("parses true: "+val, func(t *testing.T) {
			t.Setenv(key, val)
			got, err := envBool(key, false)
			if err != nil {
				t.Fatalf("envBool() unexpected error: %v", err)
			}
			if !got {
				t.Errorf("envBoolOrDefault() = false, want true for %q", val)
			}
		})
	}

	for _, val := range falseCases {
		val := val
		t.Run("parses false: "+val, func(t *testing.T) {
			t.Setenv(key, val)
			got, err := envBool(key, true)
			if err != nil {
				t.Fatalf("envBool() unexpected error: %v", err)
			}
			if got {
				t.Errorf("envBoolOrDefault() = true, want false for %q", val)
			}
		})
	}

	t.Run("returns fallback when not set", func(t *testing.T) {
		os.Unsetenv(key)
		got, err := envBool(key, true)
		if err != nil {
			t.Fatalf("envBool() unexpected error: %v", err)
		}
		if !got {
			t.Errorf("envBoolOrDefault() = false, want true (fallback)")
		}
	})

	t.Run("returns error when invalid value", func(t *testing.T) {
		t.Setenv(key, "yes") // not a valid strconv.ParseBool value
		if _, err := envBool(key, true); err == nil {
			t.Error("envBool() expected error, got nil")
		}
	})
}

// --- LoadConfig() ---

// loadConfigEnvKeys lists all env vars read by LoadConfig.
var loadConfigEnvKeys = []string{"APP_ENV", "PORT", "READ_TIMEOUT_SECONDS", "ALLOWED_ORIGIN", "DEBUG"}

// clearLoadConfigEnv unsets all env vars that LoadConfig reads and restores
// them when the test finishes. This prevents godotenv state leakage between
// subtests, since godotenv.Load sets OS-level variables.
func clearLoadConfigEnv(t *testing.T) {
	t.Helper()
	for _, k := range loadConfigEnvKeys {
		old, existed := os.LookupEnv(k)
		os.Unsetenv(k)
		if existed {
			k := k
			old := old
			t.Cleanup(func() { os.Setenv(k, old) })
		} else {
			k := k
			t.Cleanup(func() { os.Unsetenv(k) })
		}
	}
}

func TestLoadConfig(t *testing.T) {
	t.Run("requires environment option", func(t *testing.T) {
		_, err := LoadConfig(Options{EnvFile: ".env.dev"})
		if err == nil {
			t.Fatal("LoadConfig() expected error, got nil")
		}
		if err.Error() != "environment option is required" {
			t.Errorf("error = %q, want %q", err, "environment option is required")
		}
	})

	t.Run("requires environment file option", func(t *testing.T) {
		_, err := LoadConfig(Options{Environment: EnvDevelopment})
		if err == nil {
			t.Fatal("LoadConfig() expected error, got nil")
		}
		if err.Error() != "environment file option is required" {
			t.Errorf("error = %q, want %q", err, "environment file option is required")
		}
	})

	t.Run("returns error when selected environment file is missing", func(t *testing.T) {
		clearLoadConfigEnv(t)
		original, _ := os.Getwd()
		tmp := t.TempDir()
		if err := os.Chdir(tmp); err != nil {
			t.Fatalf("failed to chdir to tempdir: %v", err)
		}
		defer os.Chdir(original)

		_, err := LoadConfig(Options{Environment: EnvDevelopment, EnvFile: ".env.dev"})
		if err == nil {
			t.Fatal("LoadConfig() expected error, got nil")
		}
	})

	t.Run("requires APP_ENV in selected file", func(t *testing.T) {
		clearLoadConfigEnv(t)
		envFile := writeEnvironmentFile(t, "PORT=8080\n")

		_, err := LoadConfig(Options{Environment: EnvDevelopment, EnvFile: envFile})
		if err == nil {
			t.Fatal("LoadConfig() expected error, got nil")
		}
		if err.Error() != "APP_ENV is required" {
			t.Errorf("error = %q, want %q", err, "APP_ENV is required")
		}
	})

	t.Run("rejects environment mismatch", func(t *testing.T) {
		clearLoadConfigEnv(t)
		envFile := writeEnvironmentFile(t, "APP_ENV=prod\n")

		_, err := LoadConfig(Options{Environment: EnvDevelopment, EnvFile: envFile})
		if err == nil {
			t.Fatal("LoadConfig() expected error, got nil")
		}
		want := "environment mismatch: selected \"dev\", APP_ENV is \"prod\""
		if err.Error() != want {
			t.Errorf("error = %q, want %q", err, want)
		}
	})

	t.Run("rejects invalid DEBUG", func(t *testing.T) {
		clearLoadConfigEnv(t)
		envFile := writeEnvironmentFile(t, "APP_ENV=dev\nDEBUG=yes\n")

		_, err := LoadConfig(Options{Environment: EnvDevelopment, EnvFile: envFile})
		if err == nil {
			t.Fatal("LoadConfig() expected error, got nil")
		}
		if !strings.Contains(err.Error(), "DEBUG must be a boolean") {
			t.Errorf("error = %q, want DEBUG boolean validation", err)
		}
	})

	t.Run("rejects invalid READ_TIMEOUT_SECONDS", func(t *testing.T) {
		clearLoadConfigEnv(t)
		envFile := writeEnvironmentFile(t, "APP_ENV=dev\nREAD_TIMEOUT_SECONDS=slow\n")

		_, err := LoadConfig(Options{Environment: EnvDevelopment, EnvFile: envFile})
		if err == nil {
			t.Fatal("LoadConfig() expected error, got nil")
		}
		if !strings.Contains(err.Error(), "READ_TIMEOUT_SECONDS must be an integer") {
			t.Errorf("error = %q, want read timeout integer validation", err)
		}
	})

	t.Run("loads config from env file", func(t *testing.T) {
		clearLoadConfigEnv(t)
		tmp := t.TempDir()
		original, _ := os.Getwd()
		if err := os.Chdir(tmp); err != nil {
			t.Fatalf("failed to chdir to tempdir: %v", err)
		}
		defer os.Chdir(original)

		envContent := "APP_ENV=prod\nPORT=9090\nREAD_TIMEOUT_SECONDS=10\nALLOWED_ORIGIN=https://example.com\nDEBUG=false\n"
		if err := os.WriteFile(".env.prod", []byte(envContent), 0600); err != nil {
			t.Fatalf("failed to write .env.prod: %v", err)
		}

		cfg, err := LoadConfig(Options{Environment: EnvProduction, EnvFile: ".env.prod"})
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.Environment != "prod" {
			t.Errorf("Environment = %q, want %q", cfg.Environment, "prod")
		}
		if cfg.Port != "9090" {
			t.Errorf("Port = %q, want %q", cfg.Port, "9090")
		}
		if cfg.ReadTimeout != 10*time.Second {
			t.Errorf("ReadTimeout = %v, want %v", cfg.ReadTimeout, 10*time.Second)
		}
		if cfg.AllowedOrigin != "https://example.com" {
			t.Errorf("AllowedOrigin = %q, want %q", cfg.AllowedOrigin, "https://example.com")
		}
		if cfg.Debug {
			t.Errorf("Debug = true, want false")
		}
	})

	t.Run("uses defaults for missing optional keys", func(t *testing.T) {
		clearLoadConfigEnv(t)
		tmp := t.TempDir()
		original, _ := os.Getwd()
		if err := os.Chdir(tmp); err != nil {
			t.Fatalf("failed to chdir to tempdir: %v", err)
		}
		defer os.Chdir(original)

		// Only the required keys
		envContent := "PORT=8080\nAPP_ENV=dev\n"
		if err := os.WriteFile(".env.dev", []byte(envContent), 0600); err != nil {
			t.Fatalf("failed to write .env.dev: %v", err)
		}

		cfg, err := LoadConfig(Options{Environment: EnvDevelopment, EnvFile: ".env.dev"})
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if cfg.ReadTimeout != 5*time.Second {
			t.Errorf("ReadTimeout = %v, want default 5s", cfg.ReadTimeout)
		}
		if cfg.AllowedOrigin != "http://localhost:5173" {
			t.Errorf("AllowedOrigin = %q, want default", cfg.AllowedOrigin)
		}
		// APP_ENV=dev => Debug defaults to true
		if !cfg.Debug {
			t.Errorf("Debug = false, want true for dev environment")
		}
	})

	t.Run("returns error when port is missing from env file", func(t *testing.T) {
		clearLoadConfigEnv(t)
		tmp := t.TempDir()
		original, _ := os.Getwd()
		if err := os.Chdir(tmp); err != nil {
			t.Fatalf("failed to chdir to tempdir: %v", err)
		}
		defer os.Chdir(original)

		// PORT and APP_ENV explicitly empty
		envContent := "PORT=\nAPP_ENV=\n"
		if err := os.WriteFile(".env.dev", []byte(envContent), 0600); err != nil {
			t.Fatalf("failed to write .env.dev: %v", err)
		}

		_, err := LoadConfig(Options{Environment: EnvDevelopment, EnvFile: ".env.dev"})
		if err == nil {
			t.Error("LoadConfig() expected validation error, got nil")
		}
	})

	t.Run("enables debug when option is set", func(t *testing.T) {
		clearLoadConfigEnv(t)
		t.Setenv("APP_ENV", "prod")
		t.Setenv("ALLOWED_ORIGIN", "https://example.com")
		envFile := filepath.Join(t.TempDir(), ".env.prod")
		if err := os.WriteFile(envFile, []byte("APP_ENV=prod\n"), 0600); err != nil {
			t.Fatalf("failed to write environment file: %v", err)
		}

		cfg, err := LoadConfig(Options{
			Environment: EnvProduction,
			EnvFile:     envFile,
			Debug:       true,
		})
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}

		if !cfg.Debug {
			t.Errorf("Debug = false, want true when debug option is enabled")
		}
	})

	t.Run("prod requires non-local allowed origin", func(t *testing.T) {
		clearLoadConfigEnv(t)
		t.Setenv("APP_ENV", "prod")
		envFile := filepath.Join(t.TempDir(), ".env.prod")
		if err := os.WriteFile(envFile, []byte("APP_ENV=prod\n"), 0600); err != nil {
			t.Fatalf("failed to write environment file: %v", err)
		}

		_, err := LoadConfig(Options{Environment: EnvProduction, EnvFile: envFile})
		if err == nil {
			t.Error("LoadConfig() expected validation error, got nil")
		}
	})
}

func writeEnvironmentFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write environment file: %v", err)
	}

	return path
}
