package infrastructure

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestNewTokenService(t *testing.T) {
	validSecret := []byte("0123456789abcdef0123456789abcdef")

	t.Run("accepts valid config", func(t *testing.T) {
		svc, err := NewTokenService(TokenServiceConfig{
			Secret:   validSecret,
			Issuer:   "golist",
			Audience: "clients",
			Lifetime: 15 * time.Minute,
		})
		if err != nil {
			t.Fatalf("NewTokenService() unexpected error: %v", err)
		}
		if svc == nil {
			t.Fatal("NewTokenService() returned nil service")
		}
	})

	t.Run("rejects secret shorter than 32 bytes", func(t *testing.T) {
		_, err := NewTokenService(TokenServiceConfig{
			Secret:   []byte("short-secret"),
			Issuer:   "golist",
			Audience: "clients",
			Lifetime: 15 * time.Minute,
		})
		if err == nil {
			t.Fatal("NewTokenService() expected error, got nil")
		}
	})

	t.Run("rejects empty issuer", func(t *testing.T) {
		_, err := NewTokenService(TokenServiceConfig{
			Secret:   validSecret,
			Issuer:   "",
			Audience: "clients",
			Lifetime: 15 * time.Minute,
		})
		if err == nil {
			t.Fatal("NewTokenService() expected error, got nil")
		}
	})

	t.Run("rejects empty audience", func(t *testing.T) {
		_, err := NewTokenService(TokenServiceConfig{
			Secret:   validSecret,
			Issuer:   "golist",
			Audience: "",
			Lifetime: 15 * time.Minute,
		})
		if err == nil {
			t.Fatal("NewTokenService() expected error, got nil")
		}
	})

	t.Run("rejects zero lifetime", func(t *testing.T) {
		_, err := NewTokenService(TokenServiceConfig{
			Secret:   validSecret,
			Issuer:   "golist",
			Audience: "clients",
			Lifetime: 0,
		})
		if err == nil {
			t.Fatal("NewTokenService() expected error, got nil")
		}
	})

	t.Run("rejects negative lifetime", func(t *testing.T) {
		_, err := NewTokenService(TokenServiceConfig{
			Secret:   validSecret,
			Issuer:   "golist",
			Audience: "clients",
			Lifetime: -1 * time.Minute,
		})
		if err == nil {
			t.Fatal("NewTokenService() expected error, got nil")
		}
	})

	t.Run("copies provided secret", func(t *testing.T) {
		provided := []byte("0123456789abcdef0123456789abcdef")
		svc, err := NewTokenService(TokenServiceConfig{
			Secret:   provided,
			Issuer:   "golist",
			Audience: "clients",
			Lifetime: 15 * time.Minute,
		})
		if err != nil {
			t.Fatalf("NewTokenService() unexpected error: %v", err)
		}

		originalFirstByte := svc.secret[0]
		provided[0] = 'X'
		if svc.secret[0] != originalFirstByte {
			t.Fatal("service secret changed after mutating input slice")
		}
	})
}

func TestTokenServiceIssue(t *testing.T) {
	now := time.Date(2026, time.July, 20, 12, 0, 0, 0, time.UTC)
	lifetime := 15 * time.Minute
	svc := mustNewTokenService(t, TokenServiceConfig{
		Secret:   []byte("0123456789abcdef0123456789abcdef"),
		Issuer:   "golist",
		Audience: "golist-clients",
		Lifetime: lifetime,
	})
	svc.now = func() time.Time { return now }

	userID := uuid.MustParse("7f8ec6fe-1a0c-498d-a985-ca22f7735814")
	tokenString, expiresAt, err := svc.Issue(userID)
	if err != nil {
		t.Fatalf("Issue() unexpected error: %v", err)
	}

	claims := new(AccessClaims)
	parsed, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return svc.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithoutClaimsValidation(),
	)
	if err != nil {
		t.Fatalf("ParseWithClaims() unexpected error: %v", err)
	}
	if !parsed.Valid {
		t.Fatal("token should be valid")
	}

	t.Run("contains expected issuer", func(t *testing.T) {
		if claims.Issuer != "golist" {
			t.Fatalf("claims.Issuer = %q, want %q", claims.Issuer, "golist")
		}
	})

	t.Run("contains expected subject UUID", func(t *testing.T) {
		if claims.Subject != userID.String() {
			t.Fatalf("claims.Subject = %q, want %q", claims.Subject, userID.String())
		}
	})

	t.Run("contains expected audience", func(t *testing.T) {
		if len(claims.Audience) != 1 || claims.Audience[0] != "golist-clients" {
			t.Fatalf("claims.Audience = %v, want [%q]", claims.Audience, "golist-clients")
		}
	})

	t.Run("contains issued at", func(t *testing.T) {
		if claims.IssuedAt == nil {
			t.Fatal("claims.IssuedAt should be present")
		}
		if !claims.IssuedAt.Time.Equal(now) {
			t.Fatalf(
				"claims.IssuedAt = %v, want %v",
				claims.IssuedAt.Time,
				now,
			)
		}
	})

	t.Run("contains expiration", func(t *testing.T) {
		if claims.ExpiresAt == nil {
			t.Fatal("claims.ExpiresAt should be present")
		}
		want := now.Add(lifetime)
		if !claims.ExpiresAt.Time.Equal(want) {
			t.Fatalf(
				"claims.ExpiresAt = %v, want %v",
				claims.ExpiresAt.Time,
				want,
			)
		}
	})

	t.Run("expiresAt equals now plus lifetime", func(t *testing.T) {
		want := now.Add(lifetime)
		if !expiresAt.Equal(want) {
			t.Fatalf("expiresAt = %v, want %v", expiresAt, want)
		}
	})

	t.Run("issue then parse returns same user", func(t *testing.T) {
		gotUserID, err := svc.Parse(tokenString)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}
		if gotUserID != userID {
			t.Fatalf("Parse() userID = %s, want %s", gotUserID, userID)
		}
	})
}

func TestTokenServiceParse(t *testing.T) {
	now := time.Date(2026, time.July, 20, 12, 0, 0, 0, time.UTC)
	secret := []byte("0123456789abcdef0123456789abcdef")
	svc := mustNewTokenService(t, TokenServiceConfig{
		Secret:   secret,
		Issuer:   "golist",
		Audience: "golist-clients",
		Lifetime: 15 * time.Minute,
	})
	svc.now = func() time.Time { return now }
	userID := uuid.MustParse("2be274be-dcd5-4b57-b9a7-173311ea8715")

	validClaims := AccessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "golist",
			Subject:   userID.String(),
			Audience:  jwt.ClaimStrings{"golist-clients"},
			IssuedAt:  jwt.NewNumericDate(now.Add(-1 * time.Minute)),
			ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
		},
	}

	t.Run("accepts valid token", func(t *testing.T) {
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, validClaims)

		got, err := svc.Parse(tokenString)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}
		if got != userID {
			t.Fatalf("Parse() userID = %s, want %s", got, userID)
		}
	})

	t.Run("rejects expired token", func(t *testing.T) {
		claims := validClaims
		claims.ExpiresAt = jwt.NewNumericDate(now.Add(-1 * time.Minute))
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("rejects signature signed with different key", func(t *testing.T) {
		tokenString := mustSignToken(
			t,
			jwt.SigningMethodHS256,
			[]byte("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
			validClaims,
		)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("rejects different issuer", func(t *testing.T) {
		claims := validClaims
		claims.Issuer = "other-issuer"
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("rejects different audience", func(t *testing.T) {
		claims := validClaims
		claims.Audience = jwt.ClaimStrings{"other-audience"}
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("rejects token without expiration", func(t *testing.T) {
		claims := validClaims
		claims.ExpiresAt = nil
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("rejects empty subject", func(t *testing.T) {
		claims := validClaims
		claims.Subject = ""
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("rejects non UUID subject", func(t *testing.T) {
		claims := validClaims
		claims.Subject = "not-a-uuid"
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("rejects malformed token text", func(t *testing.T) {
		_, err := svc.Parse("this is not a token")
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("rejects token signed with algorithm other than HS256", func(t *testing.T) {
		tokenString := mustSignToken(t, jwt.SigningMethodHS384, secret, validClaims)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("accepts token expired within 30 second leeway", func(t *testing.T) {
		claims := validClaims
		claims.ExpiresAt = jwt.NewNumericDate(now.Add(-29 * time.Second))
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		got, err := svc.Parse(tokenString)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}
		if got != userID {
			t.Fatalf("Parse() userID = %s, want %s", got, userID)
		}
	})

	t.Run("rejects token expired more than 30 seconds ago", func(t *testing.T) {
		claims := validClaims
		claims.ExpiresAt = jwt.NewNumericDate(now.Add(-31 * time.Second))
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("accepts issued at within 30 second leeway", func(t *testing.T) {
		claims := validClaims
		claims.IssuedAt = jwt.NewNumericDate(now.Add(29 * time.Second))
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		got, err := svc.Parse(tokenString)
		if err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}
		if got != userID {
			t.Fatalf("Parse() userID = %s, want %s", got, userID)
		}
	})

	t.Run("rejects issued at beyond 30 second leeway", func(t *testing.T) {
		claims := validClaims
		claims.IssuedAt = jwt.NewNumericDate(now.Add(31 * time.Second))
		tokenString := mustSignToken(t, jwt.SigningMethodHS256, secret, claims)

		_, err := svc.Parse(tokenString)
		if !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("Parse() error = %v, want ErrInvalidToken", err)
		}
	})
}

func mustNewTokenService(t *testing.T, cfg TokenServiceConfig) *TokenService {
	t.Helper()

	svc, err := NewTokenService(cfg)
	if err != nil {
		t.Fatalf("NewTokenService() unexpected error: %v", err)
	}

	return svc
}

func mustSignToken(
	t *testing.T,
	method jwt.SigningMethod,
	secret []byte,
	claims AccessClaims,
) string {
	t.Helper()

	token := jwt.NewWithClaims(method, claims)
	signed, err := token.SignedString(secret)
	if err != nil {
		t.Fatalf("SignedString() unexpected error: %v", err)
	}

	return signed
}
