package email

import (
	domainEmail "github.com/TechBuilder-360/Rental-API/pkg/domain/email"
)

// Email defines the email provider capability interface.
type Email = domainEmail.Email

// Message represents an email message (aliased from pkg/domain/email).
type Message = domainEmail.Message

// Attachment represents an email attachment (aliased from pkg/domain/email).
type Attachment = domainEmail.Attachment
