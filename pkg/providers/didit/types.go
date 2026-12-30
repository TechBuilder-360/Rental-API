package didit

import "github.com/TechBuilder-360/Rental-API/pkg/domain/verification"

// Type aliases linking Didit types directly to the verification.Provider interface.
type (
	SessionStatus         = verification.SessionStatus
	CreateSessionRequest  = verification.CreateSessionRequest
	CreateSessionResponse = verification.CreateSessionResponse
	DecisionDetail        = verification.DecisionDetail
	DecisionResponse      = verification.DecisionResponse
	WebhookEvent          = verification.WebhookEvent
)

// APIError represents an error returned by the Didit API.
type APIError struct {
	StatusCode int    `json:"-"`
	Detail     string `json:"detail,omitempty"`
	Message    string `json:"message,omitempty"`
}
