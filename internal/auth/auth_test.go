// SPDX-License-Identifier: AGPL-3.0-or-later

package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// SC-008: JWT issue and verify round-trip.
func TestGenerateAndValidateClaims(t *testing.T) {
	secret := "test-secret-key"
	pair, err := GenerateTokenPair(1, "alice", RoleStationOwner, secret)
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	claims, err := ValidateClaims(pair.AccessToken, secret)
	if err != nil {
		t.Fatalf("ValidateClaims: %v", err)
	}

	if claims.UserID != 1 {
		t.Errorf("expected UserID=1, got %d", claims.UserID)
	}
	if claims.Username != "alice" {
		t.Errorf("expected Username=alice, got %s", claims.Username)
	}
	if claims.Role != RoleStationOwner {
		t.Errorf("expected Role=%s, got %s", RoleStationOwner, claims.Role)
	}
}

// SC-008: wrong secret is rejected.
func TestValidateClaims_WrongSecret(t *testing.T) {
	pair, err := GenerateTokenPair(1, "alice", RoleStationOwner, "correct-secret")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	_, err = ValidateClaims(pair.AccessToken, "wrong-secret")
	if err == nil {
		t.Error("expected error for wrong secret, got nil")
	}
}

// SC-008: expired token is rejected.
func TestValidateClaims_Expired(t *testing.T) {
	secret := "test-secret"
	claims := Claims{
		UserID:   2,
		Username: "bob",
		Role:     RoleStationOwner,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			Subject:   "2",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	_, err = ValidateClaims(signed, secret)
	if err == nil {
		t.Error("expected error for expired token, got nil")
	}
}

// SC-008: malformed token string is rejected.
func TestValidateClaims_Malformed(t *testing.T) {
	_, err := ValidateClaims("not.a.jwt", "secret")
	if err == nil {
		t.Error("expected error for malformed token, got nil")
	}
}

// SC-008: HashPassword and CheckPassword round-trip.
func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("mysecretpassword")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if !CheckPassword(hash, "mysecretpassword") {
		t.Error("CheckPassword returned false for correct password")
	}
	if CheckPassword(hash, "wrongpassword") {
		t.Error("CheckPassword returned true for wrong password")
	}
}

// SC-008: refresh token is non-empty and different each call.
func TestGenerateTokenPair_RefreshTokenUnique(t *testing.T) {
	pair1, _ := GenerateTokenPair(1, "alice", RoleSuperadmin, "secret")
	pair2, _ := GenerateTokenPair(1, "alice", RoleSuperadmin, "secret")

	if pair1.RefreshToken == "" {
		t.Error("expected non-empty refresh token")
	}
	if pair1.RefreshToken == pair2.RefreshToken {
		t.Error("refresh tokens should be unique across calls")
	}
}

// SC-008: RefreshTokenHash is deterministic and non-empty.
func TestRefreshTokenHash(t *testing.T) {
	raw := "some-refresh-token"
	h1 := RefreshTokenHash(raw)
	h2 := RefreshTokenHash(raw)

	if h1 == "" {
		t.Error("expected non-empty hash")
	}
	if h1 != h2 {
		t.Error("RefreshTokenHash must be deterministic")
	}
	if h1 == raw {
		t.Error("hash must differ from raw token")
	}
}
