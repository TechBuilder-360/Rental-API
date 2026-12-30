package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTokenManager(t *testing.T) {
	secret := "a-very-long-secret-key-that-is-at-least-32-bytes"
	mgr, err := NewTokenManager(secret, "test-issuer", 15*time.Minute)
	if err != nil {
		t.Fatalf("failed to create token manager: %v", err)
	}

	userID := uuid.New()
	email := "user@example.com"
	sessionID := uuid.NewString()

	token, exp, err := mgr.IssueAccessToken(userID, email, sessionID)
	if err != nil {
		t.Fatalf("failed to issue token: %v", err)
	}

	if token == "" {
		t.Fatal("expected token to not be empty")
	}
	if exp.Before(time.Now()) {
		t.Fatal("expected expiry to be in the future")
	}

	claims, err := mgr.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("failed to parse valid token: %v", err)
	}

	parsedID, err := claims.UserID()
	if err != nil {
		t.Fatalf("failed to extract user id: %v", err)
	}

	if parsedID != userID {
		t.Errorf("expected user id %v, got %v", userID, parsedID)
	}
	if claims.Email != email {
		t.Errorf("expected email %s, got %s", email, claims.Email)
	}
	if claims.SessionID != sessionID {
		t.Errorf("expected session id %s, got %s", sessionID, claims.SessionID)
	}

	// Invalid token should fail
	_, err = mgr.ParseAccessToken("invalid.jwt.token")
	if err != ErrInvalidToken {
		t.Errorf("expected ErrInvalidToken, got %v", err)
	}
}

func TestTokenManager_OTPVerifyToken(t *testing.T) {
	secret := "a-very-long-secret-key-that-is-at-least-32-bytes"
	mgr, err := NewTokenManager(secret, "test-issuer", 15*time.Minute)
	if err != nil {
		t.Fatalf("failed to create token manager: %v", err)
	}

	userID := uuid.New()
	email := "user@example.com"

	otpToken, err := mgr.IssueOTPVerifyToken(userID, email, 5*time.Minute)
	if err != nil {
		t.Fatalf("failed to issue otp verify token: %v", err)
	}

	claims, err := mgr.ParseOTPVerifyToken(otpToken)
	if err != nil {
		t.Fatalf("failed to parse otp verify token: %v", err)
	}
	parsedID, err := claims.UserID()
	if err != nil || parsedID != userID {
		t.Errorf("expected user id %v, got %v (err=%v)", userID, parsedID, err)
	}
	if claims.Email != email {
		t.Errorf("expected email %s, got %s", email, claims.Email)
	}

	// OTP verify token must not be accepted as an access token
	if _, err := mgr.ParseAccessToken(otpToken); err != ErrInvalidToken {
		t.Errorf("expected ErrInvalidToken when parsing OTP token as access token, got %v", err)
	}

	// Access token must not be accepted as an OTP verify token
	accessToken, _, err := mgr.IssueAccessToken(userID, email, uuid.NewString())
	if err != nil {
		t.Fatalf("failed to issue access token: %v", err)
	}
	if _, err := mgr.ParseOTPVerifyToken(accessToken); err != ErrInvalidToken {
		t.Errorf("expected ErrInvalidToken when parsing access token as OTP token, got %v", err)
	}

	// Expired OTP verify token must fail
	now := time.Now()
	mgr.now = func() time.Time { return now.Add(6 * time.Minute) }
	if _, err := mgr.ParseOTPVerifyToken(otpToken); err != ErrInvalidToken {
		t.Errorf("expected ErrInvalidToken for expired OTP token, got %v", err)
	}
}
