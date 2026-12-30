package didit

import (
	"time"

	"github.com/TechBuilder-360/Rental-API/pkg/domain/verification"
)

const (
	StatusCreated    = verification.StatusCreated
	StatusInProgress = verification.StatusInProgress
	StatusApproved   = verification.StatusApproved
	StatusDeclined   = verification.StatusDeclined
	StatusReview     = verification.StatusReview
	StatusExpired    = verification.StatusExpired
	StatusAbandoned  = verification.StatusAbandoned
)

const (
	DefaultBaseURL          = "https://verification.didit.me"
	DefaultWebhookTolerance = 5 * time.Minute
)
