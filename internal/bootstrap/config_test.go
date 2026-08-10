package bootstrap

import (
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
				Environment:     "dev",
				Port:            "8080",
				AllowedOrigin:   "http://localhost:5173",
				ReadTimeout:     5 * time.Second,
				ShutdownTimeout: 10 * time.Second,
				JWT: JWTConfig{
					Secret:     []byte("0123456789abcdef0123456789abcdef"),
					Issuer:     "golist-test",
					Audience:   "golist-clients",
					ClientIDs:  []string{"golist-mobile", "golist-swagger"},
					AccessTTL:  15 * time.Minute,
					RefreshTTL: 48 * time.Hour,
				},
				Database: DBConfig{
					URL:             "postgres://golist:secret@localhost:5432/golist",
					MaxOpenConns:    10,
					MaxIdleConns:    5,
					ConnMaxIdleTime: 5 * time.Minute,
					ConnMaxLifetime: 30 * time.Minute,
				},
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
		{
			name: "zero refresh ttl",
			cfg: Config{
				Environment:   "dev",
				Port:          "8080",
				AllowedOrigin: "http://localhost:5173",
				ReadTimeout:   5 * time.Second,
				JWT: JWTConfig{
					Secret:     []byte("0123456789abcdef0123456789abcdef"),
					Issuer:     "golist-test",
					Audience:   "golist-clients",
					ClientIDs:  []string{"golist-mobile"},
					AccessTTL:  15 * time.Minute,
					RefreshTTL: 0,
				},
				Database: DBConfig{
					URL:             "postgres://golist:secret@localhost:5432/golist",
					MaxOpenConns:    10,
					MaxIdleConns:    5,
					ConnMaxIdleTime: 5 * time.Minute,
					ConnMaxLifetime: 30 * time.Minute,
				},
			},
			wantErr: true,
			errMsg:  "JWT refresh TTL must be greater than zero",
		},
		{
			name: "negative refresh ttl",
			cfg: Config{
				Environment:     "dev",
				Port:            "8080",
				AllowedOrigin:   "http://localhost:5173",
				ReadTimeout:     5 * time.Second,
				ShutdownTimeout: 10 * time.Second,
				JWT: JWTConfig{
					Secret:     []byte("0123456789abcdef0123456789abcdef"),
					Issuer:     "golist-test",
					Audience:   "golist-clients",
					ClientIDs:  []string{"golist-mobile"},
					AccessTTL:  15 * time.Minute,
					RefreshTTL: -1 * time.Second,
				},
				Database: DBConfig{
					URL:             "postgres://golist:secret@localhost:5432/golist",
					MaxOpenConns:    10,
					MaxIdleConns:    5,
					ConnMaxIdleTime: 5 * time.Minute,
					ConnMaxLifetime: 30 * time.Minute,
				},
			},
			wantErr: true,
			errMsg:  "JWT refresh TTL must be greater than zero",
		},
		{
			name: "zero shutdown timeout",
			cfg: Config{
				Environment:     "dev",
				Port:            "8080",
				AllowedOrigin:   "http://localhost:5173",
				ReadTimeout:     5 * time.Second,
				ShutdownTimeout: 0,
				JWT: JWTConfig{
					Secret:     []byte("0123456789abcdef0123456789abcdef"),
					Issuer:     "golist-test",
					Audience:   "golist-clients",
					ClientIDs:  []string{"golist-mobile"},
					AccessTTL:  15 * time.Minute,
					RefreshTTL: 48 * time.Hour,
				},
				Database: DBConfig{
					URL:             "postgres://golist:secret@localhost:5432/golist",
					MaxOpenConns:    10,
					MaxIdleConns:    5,
					ConnMaxIdleTime: 5 * time.Minute,
					ConnMaxLifetime: 30 * time.Minute,
				},
			},
			wantErr: true,
			errMsg:  "shutdown timeout must be greater than zero",
		},
		{
			name: "negative shutdown timeout",
			cfg: Config{
				Environment:     "dev",
				Port:            "8080",
				AllowedOrigin:   "http://localhost:5173",
				ReadTimeout:     5 * time.Second,
				ShutdownTimeout: -1 * time.Second,
				JWT: JWTConfig{
					Secret:     []byte("0123456789abcdef0123456789abcdef"),
					Issuer:     "golist-test",
					Audience:   "golist-clients",
					ClientIDs:  []string{"golist-mobile"},
					AccessTTL:  15 * time.Minute,
					RefreshTTL: 48 * time.Hour,
				},
				Database: DBConfig{
					URL:             "postgres://golist:secret@localhost:5432/golist",
					MaxOpenConns:    10,
					MaxIdleConns:    5,
					ConnMaxIdleTime: 5 * time.Minute,
					ConnMaxLifetime: 30 * time.Minute,
				},
			},
			wantErr: true,
			errMsg:  "shutdown timeout must be greater than zero",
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

func TestDBConfig_validate(t *testing.T) {
	valid := DBConfig{
		URL:             "postgres://golist:secret@localhost:5432/golist",
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxIdleTime: 5 * time.Minute,
		ConnMaxLifetime: 30 * time.Minute,
	}

	tests := []struct {
		name   string
		change func(*DBConfig)
		errMsg string
	}{
		{"empty URL", func(c *DBConfig) { c.URL = "" }, "database URL is required"},
		{"zero max open", func(c *DBConfig) { c.MaxOpenConns = 0 }, "database max open connections must be greater than zero"},
		{"negative max idle", func(c *DBConfig) { c.MaxIdleConns = -1 }, "database max idle connections can't be negative"},
		{"max idle exceeds max open", func(c *DBConfig) { c.MaxIdleConns = 11 }, "database max idle connections can't exceed max open connections"},
		{"zero max idle time", func(c *DBConfig) { c.ConnMaxIdleTime = 0 }, "database max idle time must be greater than zero"},
		{"zero max lifetime", func(c *DBConfig) { c.ConnMaxLifetime = 0 }, "database max lifetime must be greater than zero"},
	}

	if err := valid.validate(); err != nil {
		t.Fatalf("valid DBConfig returned error: %v", err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid
			tt.change(&cfg)

			err := cfg.validate()
			if err == nil {
				t.Fatal("validate() expected error, got nil")
			}
			if err.Error() != tt.errMsg {
				t.Errorf("validate() error = %q, want %q", err, tt.errMsg)
			}
		})
	}
}

func TestJWTConfig_validate(t *testing.T) {
	valid := JWTConfig{
		Secret:    []byte("0123456789abcdef0123456789abcdef"),
		Issuer:    "golist",
		Audience:  "golist-clients",
		ClientIDs: []string{"golist-mobile", "golist-swagger"},
		AccessTTL: 15 * time.Minute,
	}

	tests := []struct {
		name   string
		change func(*JWTConfig)
		errMsg string
	}{
		{
			name: "valid config",
			change: func(*JWTConfig) {
			},
		},
		{
			name: "short secret",
			change: func(c *JWTConfig) {
				c.Secret = []byte("short")
			},
			errMsg: "JWT secret must be at least 32 bytes long",
		},
		{
			name: "missing issuer",
			change: func(c *JWTConfig) {
				c.Issuer = ""
			},
			errMsg: "JWT issuer is required",
		},
		{
			name: "missing audience",
			change: func(c *JWTConfig) {
				c.Audience = ""
			},
			errMsg: "JWT audience is required",
		},
		{
			name: "zero ttl",
			change: func(c *JWTConfig) {
				c.AccessTTL = 0
			},
			errMsg: "JWT access TTL must be greater than zero",
		},
		{
			name: "negative ttl",
			change: func(c *JWTConfig) {
				c.AccessTTL = -1 * time.Second
			},
			errMsg: "JWT access TTL must be greater than zero",
		},
		{
			name: "missing client IDs",
			change: func(c *JWTConfig) {
				c.ClientIDs = nil
			},
			errMsg: "JWT client IDs must be specified",
		},
		{
			name: "empty client ID",
			change: func(c *JWTConfig) {
				c.ClientIDs = []string{"golist-mobile", " "}
			},
			errMsg: "JWT client IDs can't contain empty values",
		},
		{
			name: "duplicate client ID",
			change: func(c *JWTConfig) {
				c.ClientIDs = []string{"golist-mobile", " golist-mobile "}
			},
			errMsg: "duplicate JWT client ID: \"golist-mobile\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid
			tt.change(&cfg)

			err := cfg.validate()
			if tt.errMsg == "" {
				if err != nil {
					t.Fatalf("validate() unexpected error: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatal("validate() expected error, got nil")
			}
			if err.Error() != tt.errMsg {
				t.Fatalf("validate() error = %q, want %q", err.Error(), tt.errMsg)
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
