package verification

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/TechBuilder-360/Rental-API/cmd/migration/seeders"
	"github.com/TechBuilder-360/Rental-API/ent"
	providerEnt "github.com/TechBuilder-360/Rental-API/ent/provider"
	entService "github.com/TechBuilder-360/Rental-API/ent/service"
	"github.com/TechBuilder-360/Rental-API/pkg/provider"
)

var (
	ErrProviderNotFound = errors.New("verification provider not found")
	ErrProviderDisabled = errors.New("verification provider is disabled")
	ErrNoActiveProvider = errors.New("no active verification provider available")
)

// SessionStatus represents the state of a verification session.
type SessionStatus string

const (
	StatusCreated    SessionStatus = "Created"
	StatusInProgress SessionStatus = "InProgress"
	StatusApproved   SessionStatus = "Approved"
	StatusDeclined   SessionStatus = "Declined"
	StatusReview     SessionStatus = "Review"
	StatusExpired    SessionStatus = "Expired"
	StatusAbandoned  SessionStatus = "Abandoned"
)

// IsTerminal returns true if the verification status is in a final state.
func (s SessionStatus) IsTerminal() bool {
	switch s {
	case StatusApproved, StatusDeclined, StatusExpired, StatusAbandoned:
		return true
	default:
		return false
	}
}

// IsApproved returns true if the status indicates successful verification.
func (s SessionStatus) IsApproved() bool {
	return s == StatusApproved
}

// IsDeclined returns true if the status indicates failed verification.
func (s SessionStatus) IsDeclined() bool {
	return s == StatusDeclined
}

// CreateSessionRequest defines the parameters for creating a new user verification session.
type CreateSessionRequest struct {
	WorkflowID  string `json:"workflow_id,omitempty"`
	VendorData  string `json:"vendor_data,omitempty"`
	CallbackURL string `json:"callback_url,omitempty"`
	Language    string `json:"language,omitempty"`
}

// CreateSessionResponse holds the output of a newly created verification session.
type CreateSessionResponse struct {
	SessionID       string        `json:"session_id"`
	SessionKind     string        `json:"session_kind,omitempty"`
	VerificationURL string        `json:"verification_url"`
	SessionToken    string        `json:"session_token,omitempty"`
	Status          SessionStatus `json:"status"`
	CreatedAt       string        `json:"created_at,omitempty"`
	ExpiresAt       string        `json:"expires_at,omitempty"`
}

// DecisionDetail provides specific decision metadata, risk score, and reason.
type DecisionDetail struct {
	Decision  string  `json:"decision"`
	RiskScore float64 `json:"risk_score,omitempty"`
	Reason    string  `json:"reason,omitempty"`
}

// DecisionResponse represents the full verification decision for a session.
type DecisionResponse struct {
	SessionID   string          `json:"session_id"`
	SessionKind string          `json:"session_kind,omitempty"`
	VendorData  string          `json:"vendor_data,omitempty"`
	Status      SessionStatus   `json:"status"`
	Decision    *DecisionDetail `json:"decision,omitempty"`
	CreatedAt   string          `json:"created_at,omitempty"`
	UpdatedAt   string          `json:"updated_at,omitempty"`
}

// WebhookEvent represents a parsed webhook notification sent by a verification provider.
type WebhookEvent struct {
	EventID    string          `json:"event_id,omitempty"`
	EventType  string          `json:"event_type"`
	SessionID  string          `json:"session_id"`
	VendorData string          `json:"vendor_data,omitempty"`
	Status     SessionStatus   `json:"status"`
	Decision   *DecisionDetail `json:"decision,omitempty"`
	Timestamp  int64           `json:"timestamp,omitempty"`
}

// Verification defines the user verification provider capability interface.
type Verification interface {
	// CreateSession creates a new hosted verification session for a user.
	CreateSession(ctx context.Context, req CreateSessionRequest) (*CreateSessionResponse, error)

	// GetDecision retrieves the verification decision and status for an existing session.
	GetDecision(ctx context.Context, sessionID string) (*DecisionResponse, error)

	// ParseWebhook verifies and decodes a provider webhook event.
	ParseWebhook(rawBody []byte, signature string, timestamp int64) (*WebhookEvent, error)
}

// Provider defines the interface that all user identity/verification providers must implement.
type Provider interface {
	provider.Impl
	// ID returns the unique machine identifier for the provider (e.g. "didit").
	ID() string
	// Name returns the human-readable display name of the provider (e.g. "Didit").
	Name() string
	Verification
}

// ServiceChecker verifies whether a provider or service is enabled in the system.
type ServiceChecker interface {
	IsServiceDisabled(ctx context.Context, identifier string) (bool, error)
}

// Selector defines the interface for selecting and resolving verification providers.
type Selector interface {
	// Select chooses a verification provider by identifier, or returns the default active provider.
	Select(ctx context.Context, identifier ...string) (Provider, error)
	// Register registers a provider.
	Register(provider Provider) error
	// Get retrieves a registered provider by its identifier.
	Get(identifier string) (Provider, error)
	// Providers returns a list of all registered providers.
	Providers() []Provider
}

// DynamicSelector resolves verification providers following the 4-step workflow:
// 1. Get the service by identifier from the Services table in db
// 2. Ensure that the Provider is enabled
// 3. Call GetImpl and ConformsTo[Verification]
// 4. Return the provider for session / webhook operations
type DynamicSelector struct {
	db        *ent.Client
	defaultID string
	providers map[string]Provider
}

// NewDynamicSelector creates a dynamic verification provider selector.
func NewDynamicSelector(db *ent.Client, defaultID string, fallbackProviders ...Provider) *DynamicSelector {
	fallbackMap := make(map[string]Provider)
	for _, p := range fallbackProviders {
		if p != nil {
			fallbackMap[strings.ToLower(p.Slug())] = p
		}
	}
	return &DynamicSelector{
		db:        db,
		defaultID: strings.ToLower(defaultID),
		providers: fallbackMap,
	}
}

// Select resolves an active verification provider based on DB configuration or explicit identifier.
func (s *DynamicSelector) Select(ctx context.Context, identifier ...string) (Provider, error) {
	targetSlug := s.defaultID
	if len(identifier) > 0 && identifier[0] != "" {
		targetSlug = strings.ToLower(identifier[0])
	}

	if s.db != nil {
		// 1. Get the service by identifier from the Services table in db
		if len(identifier) == 0 || identifier[0] == "" {
			svc, err := s.db.Service.Query().
				Where(entService.IdentifierEQ(seeders.ServiceUserIdentityVerification)).
				Only(ctx)
			if err != nil && !ent.IsNotFound(err) {
				return nil, fmt.Errorf("query verification service: %w", err)
			}
			if svc != nil {
				if svc.Disabled {
					return nil, fmt.Errorf("%w: %s", ErrProviderDisabled, seeders.ServiceUserIdentityVerification)
				}
				if svc.Provider != "" {
					targetSlug = strings.ToLower(strings.TrimSpace(svc.Provider))
				}
			}
		}

		// 2. Ensure that the Provider is enabled
		prov, err := s.db.Provider.Query().
			Where(providerEnt.SlugEQ(targetSlug)).
			Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return nil, fmt.Errorf("query provider %s: %w", targetSlug, err)
		}
		if prov != nil && !prov.Active {
			return nil, fmt.Errorf("%w: provider %s is inactive", ErrProviderDisabled, targetSlug)
		}
	}

	if targetSlug == "" {
		return nil, ErrNoActiveProvider
	}

	// 3. Call `GetImpl` and `ConformsTo[Verification]` / `ConformsTo[Provider]`
	impl, exists := provider.GetImpl(targetSlug)
	if !exists {
		// Fallback to default in registry
		impl, exists = provider.GetImpl(s.defaultID)
		if exists {
			targetSlug = s.defaultID
		}
	}

	if exists {
		if p, ok := provider.ConformsTo[Provider](impl); ok {
			return p, nil
		}
		if v, ok := provider.ConformsTo[Verification](impl); ok {
			if p, ok := v.(Provider); ok {
				return p, nil
			}
		}
		return nil, fmt.Errorf("provider %s does not conform to verification interface", targetSlug)
	}

	// Fallback to in-memory map if provided
	if p, exists := s.providers[targetSlug]; exists {
		return p, nil
	}
	if p, exists := s.providers[s.defaultID]; exists {
		return p, nil
	}

	return nil, fmt.Errorf("%w: %s", ErrProviderNotFound, targetSlug)
}

// Get retrieves a provider by its identifier.
func (s *DynamicSelector) Get(identifier string) (Provider, error) {
	impl, ok := provider.GetImpl(identifier)
	if ok {
		if p, conforms := provider.ConformsTo[Provider](impl); conforms {
			return p, nil
		}
	}
	if p, exists := s.providers[strings.ToLower(identifier)]; exists {
		return p, nil
	}
	return nil, fmt.Errorf("%w: %s", ErrProviderNotFound, identifier)
}

// Register registers a provider in the global provider registry.
func (s *DynamicSelector) Register(p Provider) error {
	if p == nil {
		return errors.New("cannot register nil provider")
	}
	provider.RegisterProvider(p)
	if s.providers == nil {
		s.providers = make(map[string]Provider)
	}
	s.providers[strings.ToLower(p.Slug())] = p
	return nil
}

// Providers returns all registered providers conforming to verification.Provider.
func (s *DynamicSelector) Providers() []Provider {
	var list []Provider
	for _, p := range provider.GetProviders() {
		if prov, ok := provider.ConformsTo[Provider](p); ok {
			list = append(list, prov)
		}
	}
	return list
}

// Registry is an in-memory implementation of the Selector interface with optional ServiceChecker support.
type Registry struct {
	providers map[string]Provider
	defaultID string
	checker   ServiceChecker
	mu        sync.RWMutex
}

// NewRegistry creates a new verification provider registry with an optional default provider identifier.
func NewRegistry(defaultID string, providers ...Provider) *Registry {
	r := &Registry{
		providers: make(map[string]Provider),
		defaultID: defaultID,
	}
	for _, p := range providers {
		_ = r.Register(p)
	}
	return r
}

// SetServiceChecker attaches a service availability checker to the registry.
func (r *Registry) SetServiceChecker(checker ServiceChecker) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.checker = checker
}

// Register adds a provider to the registry.
func (r *Registry) Register(p Provider) error {
	if p == nil {
		return errors.New("cannot register nil provider")
	}
	id := p.ID()
	if id == "" {
		return errors.New("provider ID cannot be empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[id] = p
	return nil
}

// Get retrieves a provider by its identifier without status checking.
func (r *Registry) Get(identifier string) (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, exists := r.providers[identifier]
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrProviderNotFound, identifier)
	}
	return p, nil
}

// Select resolves an active, non-disabled verification provider. If identifier is provided,
// it attempts to use that specific provider; otherwise, it returns the configured default provider.
func (r *Registry) Select(ctx context.Context, identifier ...string) (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	targetID := r.defaultID
	if len(identifier) > 0 && identifier[0] != "" {
		targetID = identifier[0]
	}

	if targetID == "" {
		return nil, ErrNoActiveProvider
	}

	// Check provider.GetImpl first
	if impl, ok := provider.GetImpl(targetID); ok {
		if p, ok := provider.ConformsTo[Provider](impl); ok {
			return p, nil
		}
	}

	p, exists := r.providers[targetID]
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrProviderNotFound, targetID)
	}

	if r.checker != nil {
		disabled, err := r.checker.IsServiceDisabled(ctx, targetID)
		if err != nil {
			return nil, fmt.Errorf("check service status for %s: %w", targetID, err)
		}
		if disabled {
			return nil, fmt.Errorf("%w: %s", ErrProviderDisabled, targetID)
		}
	}

	return p, nil
}

// Providers returns a slice of all registered verification providers.
func (r *Registry) Providers() []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]Provider, 0, len(r.providers))
	for _, p := range r.providers {
		list = append(list, p)
	}
	return list
}
