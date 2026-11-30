package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTAuthenticatorGenerateAndValidateToken(t *testing.T) {
	authenticator := NewJWTAuthenticator("test-secret", "mirrormate-api", "mirrormate")
	claims := jwt.RegisteredClaims{
		Issuer:    "mirrormate",
		Audience:  jwt.ClaimStrings{"mirrormate-api"},
		Subject:   "user-123",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	token, err := authenticator.GenerateToken(claims)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	parsed, err := authenticator.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}
	if !parsed.Valid {
		t.Fatal("ValidateToken() returned an invalid token")
	}
}

func TestJWTAuthenticatorRejectsWrongIssuer(t *testing.T) {
	authenticator := NewJWTAuthenticator("test-secret", "mirrormate-api", "mirrormate")
	claims := jwt.RegisteredClaims{
		Issuer:    "other-service",
		Audience:  jwt.ClaimStrings{"mirrormate-api"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}

	token, err := authenticator.GenerateToken(claims)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	if _, err := authenticator.ValidateToken(token); err == nil {
		t.Fatal("ValidateToken() succeeded for a token with the wrong issuer")
	}
}
