package auth

import (
	"strings"
	"testing"
	"time"
)

func TestBuildOTPEmailMessage(t *testing.T) {
	msg, err := buildOTPEmailMessage("jane@example.com", "482910", 5*time.Minute)
	if err != nil {
		t.Fatalf("buildOTPEmailMessage failed: %v", err)
	}

	if msg.To != "jane@example.com" {
		t.Errorf("expected recipient jane@example.com, got %s", msg.To)
	}
	if msg.Tag != "otp" {
		t.Errorf("expected tag otp, got %s", msg.Tag)
	}
	if !strings.Contains(msg.Subject, "verification code") {
		t.Errorf("unexpected subject: %s", msg.Subject)
	}
	if !strings.Contains(msg.HTMLBody, "482910") {
		t.Errorf("expected HTML body to contain OTP code")
	}
	if !strings.Contains(msg.HTMLBody, "5 minutes") {
		t.Errorf("expected HTML body to contain expiry text")
	}
	if !strings.Contains(msg.TextBody, "482910") || !strings.Contains(msg.TextBody, "5 minutes") {
		t.Errorf("expected text body to contain OTP and expiry, got: %s", msg.TextBody)
	}
}

func TestFormatOTPExpiry(t *testing.T) {
	if got := formatOTPExpiry(1 * time.Minute); got != "1 minute" {
		t.Errorf("expected '1 minute', got %q", got)
	}
	if got := formatOTPExpiry(30 * time.Second); got != "1 minute" {
		t.Errorf("expected '1 minute', got %q", got)
	}
	if got := formatOTPExpiry(15 * time.Minute); got != "15 minutes" {
		t.Errorf("expected '15 minutes', got %q", got)
	}
}
