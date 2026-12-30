package verification

import (
	domainVerification "github.com/TechBuilder-360/Rental-API/pkg/domain/verification"
)

// Verification defines the user verification provider capability interface.
type Verification = domainVerification.Verification

// Provider defines the full verification provider interface.
type Provider = domainVerification.Provider

// CreateSessionRequest defines the parameters for creating a new verification session.
type CreateSessionRequest = domainVerification.CreateSessionRequest

// CreateSessionResponse holds the output of a newly created verification session.
type CreateSessionResponse = domainVerification.CreateSessionResponse

// DecisionResponse represents the full verification decision for a session.
type DecisionResponse = domainVerification.DecisionResponse

// WebhookEvent represents a parsed webhook notification.
type WebhookEvent = domainVerification.WebhookEvent

// SessionStatus represents the state of a verification session.
type SessionStatus = domainVerification.SessionStatus

// Selector defines the provider selector interface.
type Selector = domainVerification.Selector
