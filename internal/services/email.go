package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/TechBuilder-360/Rental-API/cmd/migration/seeders"
	"github.com/TechBuilder-360/Rental-API/ent"
	providerEnt "github.com/TechBuilder-360/Rental-API/ent/provider"
	"github.com/TechBuilder-360/Rental-API/ent/service"
	emailDomain "github.com/TechBuilder-360/Rental-API/pkg/domain/email"
	"github.com/TechBuilder-360/Rental-API/pkg/provider"
)

var (
	ErrServiceNotFound  = errors.New("service configuration not found")
	ErrServiceDisabled  = errors.New("service is disabled")
	ErrProviderNotFound = errors.New("provider not found")
	ErrProviderInactive = errors.New("provider is inactive")
	ErrNotConforming    = errors.New("provider does not conform to Email interface")
)

// EmailService manages sending emails following the 4-step services → providers model.
type EmailService struct {
	db          *ent.Client
	defaultSlug string
}

// NewEmailService creates a new EmailService.
func NewEmailService(db *ent.Client, defaultSlug string) *EmailService {
	return &EmailService{
		db:          db,
		defaultSlug: strings.ToLower(defaultSlug),
	}
}

// SendEmail transmits an email following the 4 steps:
// 1. Get the service by identifier from the Services table in db
// 2. Ensure that the Provider is enabled
// 3. Call `GetImpl` and `ConformsTo[Email]`
// 4. Send the mail
func (s *EmailService) SendEmail(ctx context.Context, msg emailDomain.Message) error {
	targetSlug := s.defaultSlug

	if s.db != nil {
		// 1. Get the service by identifier from the Services table in db
		svc, err := s.db.Service.Query().
			Where(service.IdentifierEQ(seeders.ServiceEmailProvider)).
			Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("query email service: %w", err)
		}

		if svc != nil {
			if svc.Disabled {
				return fmt.Errorf("%w: %s", ErrServiceDisabled, seeders.ServiceEmailProvider)
			}
			if svc.Provider != "" {
				targetSlug = strings.ToLower(strings.TrimSpace(svc.Provider))
			}
		}

		// 2. Ensure that the Provider is enabled
		prov, err := s.db.Provider.Query().
			Where(providerEnt.SlugEQ(targetSlug)).
			Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("query provider %s: %w", targetSlug, err)
		}

		if prov != nil && !prov.Active {
			return fmt.Errorf("%w: provider %s is inactive", ErrProviderInactive, targetSlug)
		}
	}

	// 3. Call the `GetImpl` and `ConformsTo[Email]`
	impl, ok := provider.GetImpl(targetSlug)
	if !ok {
		// Fallback to default provider slug if specific target not found
		impl, ok = provider.GetImpl(s.defaultSlug)
		if !ok {
			return fmt.Errorf("%w: %s", ErrProviderNotFound, targetSlug)
		}
		targetSlug = s.defaultSlug
	}

	emailClient, conforms := provider.ConformsTo[emailDomain.Email](impl)
	if !conforms {
		return fmt.Errorf("%w: provider %s does not implement Email", ErrNotConforming, targetSlug)
	}

	// 4. Send the mail
	return emailClient.Send(ctx, msg)
}
