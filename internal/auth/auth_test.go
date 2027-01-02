package auth

import (
	"encoding/hex"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestValidJWT(t *testing.T) {
	userID := uuid.New()
	secret := "my-secret"

	token, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	gotID, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("ValidateJWT failed: %v", err)
	}

	if gotID != userID {
		t.Fatalf("expected %v, got %v", userID, gotID)
	}
}

func TestExpiredJWT(t *testing.T) {
	userID := uuid.New()
	secret := "my-secret"

	token, err := MakeJWT(userID, secret, -time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(token, secret)
	if err == nil {
		t.Fatal("expected an error for expired token, got nil")
	}
}

func TestWrongSecretJWT(t *testing.T) {
	userID := uuid.New()

	token, err := MakeJWT(userID, "my-secret", time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(token, "wrong-secret")
	if err == nil {
		t.Fatal("expected an error for wrong secret, got nil")
	}
}

func TestGetBearerTokenValid(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer my-token")

	token, err := GetBearerToken(headers)
	if err != nil {
		t.Fatalf("expected no error for valid token, got %v", err)
	}
	if token != "my-token" {
		t.Fatalf("expected my-token, got %v", token)
	}
}

func TestGetBearerTokenExtraWhitespace(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer   my-token  ")

	token, err := GetBearerToken(headers)
	if err != nil {
		t.Fatalf("expected no error for valid token with extra whitespace, got %v", err)
	}
	if token != "my-token" {
		t.Fatalf("expected my-token, got %q", token)
	}
}

func TestGetBearerTokenMissingHeader(t *testing.T) {
	headers := http.Header{}

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Fatal("expected an error for missing Authorization header, got nil")
	}
}

func TestGetBearerTokenMalformedHeader(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Basic abc123")

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Fatal("expected an error for non-Bearer Authorization header, got nil")
	}
}

func TestGetBearerTokenEmptyToken(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer    ")

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Fatal("expected an error for empty bearer token, got nil")
	}
}

func TestMakeRefreshToken(t *testing.T) {
	token1 := MakeRefreshToken()
	token2 := MakeRefreshToken()

	if len(token1) != 64 {
		t.Fatalf("expected token length 64, got %d", len(token1))
	}
	if _, err := hex.DecodeString(token1); err != nil {
		t.Fatalf("expected valid hex token, got error: %v", err)
	}
	if token1 == token2 {
		t.Fatal("expected different tokens on consecutive calls")
	}
}
