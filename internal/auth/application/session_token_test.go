package application

import (
	"encoding/base64"
	"testing"
)

func TestNewSessionToken(t *testing.T) {
	t.Run("returns non empty base64url token with 32 random bytes", func(t *testing.T) {
		first, err := newSessionToken()
		if err != nil {
			t.Fatalf("newSessionToken() unexpected error: %v", err)
		}
		if first == "" {
			t.Fatal("newSessionToken() token is empty")
		}

		decoded, err := base64.RawURLEncoding.DecodeString(first)
		if err != nil {
			t.Fatalf("DecodeString() unexpected error: %v", err)
		}
		if len(decoded) != 32 {
			t.Fatalf("decoded token length = %d, want 32", len(decoded))
		}

		second, err := newSessionToken()
		if err != nil {
			t.Fatalf("second newSessionToken() unexpected error: %v", err)
		}
		if first == second {
			t.Fatal("two generated tokens should differ")
		}
	})

}

func TestSessionTokenHash(t *testing.T) {
	hashA := sessionTokenHash("token-a")
	hashB := sessionTokenHash("token-a")
	hashC := sessionTokenHash("token-b")

	if hashA != hashB {
		t.Fatal("sessionTokenHash() should be deterministic for the same input")
	}
	if hashA == hashC {
		t.Fatal("sessionTokenHash() should differ for different inputs")
	}
}
