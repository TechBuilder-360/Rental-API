package didit

import (
	"fmt"
	"strings"

	"github.com/TechBuilder-360/Rental-API/pkg/provider"
)

type diditConfig struct {
	APIKey        string `env:"DIDIT_API_KEY,required"`
	WorkflowID    string `env:"DIDIT_WORKFLOW_ID,required"`
	WebhookSecret string `env:"DIDIT_WEBHOOK_SECRET,required"`
	BaseURL       string `env:"DIDIT_BASE_URL,required"`
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = e.Detail
	}
	return fmt.Sprintf("didit api error (status %d): %s", e.StatusCode, msg)
}

// Didit interacts with the Didit Verification API using resty.
type Didit struct {
}

// Compile-time checks ensuring Client implements provider.Provider, verification.Provider, and verification.Verification.
var (
	_ provider.Provider = (*Didit)(nil)
	// _ verification.Verification = (*Didit)(nil)
)

// ID returns the unique identifier for Didit.
func (c *Didit) ID() string {
	return "didit"
}

// Name returns the human-readable display name for Didit.
func (d *Didit) Name() string {
	return "Didit"
}

// DisplayName returns the human-readable display name for Didit (implements provider.Impl).
func (d *Didit) DisplayName() string {
	return d.Name()
}

// Slug returns the provider name in lower case ("didit").
func (d *Didit) Slug() string {
	return strings.ToLower(d.Name())
}
