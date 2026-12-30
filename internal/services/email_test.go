package services

import (
	"context"
	"testing"

	emailDomain "github.com/TechBuilder-360/Rental-API/pkg/domain/email"
	"github.com/TechBuilder-360/Rental-API/pkg/provider"
)

type mockEmailProvider struct {
	slug        string
	displayName string
	sent        []emailDomain.Message
}

func (m *mockEmailProvider) Slug() string        { return m.slug }
func (m *mockEmailProvider) DisplayName() string { return m.displayName }

func (m *mockEmailProvider) Send(ctx context.Context, msg emailDomain.Message) error {
	m.sent = append(m.sent, msg)
	return nil
}

func (m *mockEmailProvider) SendMail(ctx context.Context, msg emailDomain.Message) error {
	return m.Send(ctx, msg)
}

func TestEmailServiceSendFlow(t *testing.T) {
	provider.ResetProviders()

	mock := &mockEmailProvider{
		slug:        "brevo",
		displayName: "Brevo",
	}
	provider.RegisterProvider(mock)

	// Step 1 - 4 flow via EmailService
	svc := NewEmailService(nil, "brevo")

	msg := emailDomain.Message{
		To:       "user@example.com",
		Subject:  "Welcome",
		TextBody: "Welcome to Rental",
	}

	err := svc.SendEmail(context.Background(), msg)
	if err != nil {
		t.Fatalf("expected SendEmail to succeed, got %v", err)
	}

	if len(mock.sent) != 1 {
		t.Fatalf("expected 1 email sent, got %d", len(mock.sent))
	}
	if mock.sent[0].To != "user@example.com" {
		t.Errorf("expected to user@example.com, got %s", mock.sent[0].To)
	}
}

func TestEmailServiceConformsToValidation(t *testing.T) {
	provider.ResetProviders()

	// Provider that implements provider.Impl but NOT emailDomain.Email
	nonEmailProvider := &struct {
		provider.Impl
	}{}
	_ = nonEmailProvider

	type dummyImpl struct{}
	_ = dummyImpl{}

	dummy := &dummyProvider{slug: "dummy", name: "Dummy"}
	provider.RegisterProvider(dummy)

	svc := NewEmailService(nil, "dummy")
	err := svc.SendEmail(context.Background(), emailDomain.Message{To: "a@b.com"})
	if err == nil {
		t.Fatal("expected error for non-conforming provider, got nil")
	}
}

type dummyProvider struct {
	slug string
	name string
}

func (d *dummyProvider) Slug() string        { return d.slug }
func (d *dummyProvider) DisplayName() string { return d.name }
