package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/TechBuilder-360/Rental-API/cmd/migration/seeders"
	"github.com/TechBuilder-360/Rental-API/ent"
	providerEnt "github.com/TechBuilder-360/Rental-API/ent/provider"
	"github.com/TechBuilder-360/Rental-API/ent/service"
	domainVerification "github.com/TechBuilder-360/Rental-API/pkg/domain/verification"
	"github.com/TechBuilder-360/Rental-API/pkg/provider"
)

// VerificationService manages user identity verification following the 4-step services → providers model.
type VerificationService struct {
	db          *ent.Client
	defaultSlug string
}

// NewVerificationService creates a new VerificationService.
func NewVerificationService(db *ent.Client, defaultSlug string) *VerificationService {
	return &VerificationService{
		db:          db,
		defaultSlug: strings.ToLower(defaultSlug),
	}
}

// ResolveProvider resolves the active verification provider:
// 1. Get the service by identifier from the Services table in db
// 2. Ensure that the Provider is enabled
// 3. Call GetImpl and ConformsTo[Verification]
// 4. Return verification provider for use
func (s *VerificationService) ResolveProvider(ctx context.Context, overrideSlug ...string) (domainVerification.Verification, string, error) {
	targetSlug := s.defaultSlug
	if len(overrideSlug) > 0 && overrideSlug[0] != "" {
		targetSlug = strings.ToLower(overrideSlug[0])
	}

	if s.db != nil {
		// 1. Get the service by identifier from the Services table in db
		if len(overrideSlug) == 0 || overrideSlug[0] == "" {
			svc, err := s.db.Service.Query().
				Where(service.IdentifierEQ(seeders.ServiceUserIdentityVerification)).
				Only(ctx)
			if err != nil && !ent.IsNotFound(err) {
				return nil, "", fmt.Errorf("query verification service: %w", err)
			}
			if svc != nil {
				if svc.Disabled {
					return nil, "", fmt.Errorf("%w: %s", ErrServiceDisabled, seeders.ServiceUserIdentityVerification)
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
			return nil, "", fmt.Errorf("query provider %s: %w", targetSlug, err)
		}
		if prov != nil && !prov.Active {
			return nil, "", fmt.Errorf("%w: provider %s is inactive", ErrProviderInactive, targetSlug)
		}
	}

	// 3. Call `GetImpl` and `ConformsTo[Verification]`
	impl, ok := provider.GetImpl(targetSlug)
	if !ok {
		impl, ok = provider.GetImpl(s.defaultSlug)
		if !ok {
			return nil, "", fmt.Errorf("%w: %s", ErrProviderNotFound, targetSlug)
		}
		targetSlug = s.defaultSlug
	}

	client, ok := provider.ConformsTo[domainVerification.Verification](impl)
	if !ok {
		return nil, "", fmt.Errorf("%w: provider %s does not implement Verification", ErrNotConforming, targetSlug)
	}

	// 4. Return resolved provider
	return client, targetSlug, nil
}

// CreateHostedSession initiates a verification session using the dynamically resolved provider.
func (s *VerificationService) CreateHostedSession(ctx context.Context, req domainVerification.CreateSessionRequest, overrideProvider ...string) (*domainVerification.CreateSessionResponse, error) {
	client, _, err := s.ResolveProvider(ctx, overrideProvider...)
	if err != nil {
		return nil, err
	}
	return client.CreateSession(ctx, req)
}

// GetDecision retrieves the verification decision from the resolved provider.
func (s *VerificationService) GetDecision(ctx context.Context, sessionID string, overrideProvider ...string) (*domainVerification.DecisionResponse, error) {
	client, _, err := s.ResolveProvider(ctx, overrideProvider...)
	if err != nil {
		return nil, err
	}
	return client.GetDecision(ctx, sessionID)
}

// ParseWebhook parses a webhook event using the resolved provider.
func (s *VerificationService) ParseWebhook(ctx context.Context, rawBody []byte, signature string, timestamp int64, providerSlug string) (*domainVerification.WebhookEvent, error) {
	client, _, err := s.ResolveProvider(ctx, providerSlug)
	if err != nil {
		return nil, err
	}
	return client.ParseWebhook(rawBody, signature, timestamp)
}
