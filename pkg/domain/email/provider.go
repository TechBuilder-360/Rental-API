package email

import (
	"context"
	"errors"
)

var (
	ErrProviderNotFound = errors.New("email provider not found")
	ErrProviderDisabled = errors.New("email provider is disabled")
	ErrNoActiveProvider = errors.New("no active email provider available")
)

// Message represents an email message to be sent through a provider.
type Message struct {
	To          string
	Subject     string
	HTMLBody    string
	TextBody    string
	Tag         string
	ReplyTo     string
	Attachments []Attachment
}

// Attachment represents a file attached to an email.
type Attachment struct {
	Name        string
	ContentType string
	Content     []byte
}

// Email defines the email provider capability.
type Email interface {
	// Send delivers an email message.
	Send(ctx context.Context, msg Message) error
}
