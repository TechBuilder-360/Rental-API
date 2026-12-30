package services

import (
	"context"
	"testing"

	domainVerification "github.com/TechBuilder-360/Rental-API/pkg/domain/verification"
	"github.com/TechBuilder-360/Rental-API/pkg/provider"
)

type mockVerificationProvider struct {
	slug string
	name string
}

func (m *mockVerificationProvider) Slug() string        { return m.slug }
func (m *mockVerificationProvider) DisplayName() string { return m.name }
func (m *mockVerificationProvider) ID() string          { return m.slug }
func (m *mockVerificationProvider) Name() string        { return m.name }

func (m *mockVerificationProvider) CreateSession(_ context.Context, req domainVerification.CreateSessionRequest) (*domainVerification.CreateSessionResponse, error) {
	return &domainVerification.CreateSessionResponse{
		SessionID:       "sess-123",
		VerificationURL: "https://verify.mock.com/" + req.VendorData,
		Status:          domainVerification.StatusCreated,
	}, nil
}

func (m *mockVerificationProvider) GetDecision(_ context.Context, sessionID string) (*domainVerification.DecisionResponse, error) {
	return &domainVerification.DecisionResponse{
		SessionID: sessionID,
		Status:    domainVerification.StatusApproved,
	}, nil
}

func (m *mockVerificationProvider) ParseWebhook(_ []byte, _ string, _ int64) (*domainVerification.WebhookEvent, error) {
	return &domainVerification.WebhookEvent{
		SessionID: "sess-123",
		Status:    domainVerification.StatusApproved,
	}, nil
}

func TestVerificationServiceFlow(t *testing.T) {
	provider.ResetProviders()

	mock := &mockVerificationProvider{
		slug: "didit",
		name: "Didit",
	}
	provider.RegisterProvider(mock)

	svc := NewVerificationService(nil, "didit")

	resp, err := svc.CreateHostedSession(context.Background(), domainVerification.CreateSessionRequest{
		VendorData: "user-456",
	})
	if err != nil {
		t.Fatalf("expected CreateHostedSession to succeed, got %v", err)
	}

	if resp.SessionID != "sess-123" {
		t.Errorf("expected session ID sess-123, got %s", resp.SessionID)
	}
	if resp.Status != domainVerification.StatusCreated {
		t.Errorf("expected status Created, got %s", resp.Status)
	}
}

func TestVerificationServiceNonConforming(t *testing.T) {
	provider.ResetProviders()

	dummy := &dummyProvider{slug: "dummy", name: "Dummy"}
	provider.RegisterProvider(dummy)

	svc := NewVerificationService(nil, "dummy")
	_, err := svc.CreateHostedSession(context.Background(), domainVerification.CreateSessionRequest{})
	if err == nil {
		t.Fatal("expected error for non-conforming provider, got nil")
	}
}
