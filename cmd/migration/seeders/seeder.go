package seeders

import (
	"context"
	"fmt"
	"strings"

	"entgo.io/ent/dialect/sql"

	"github.com/TechBuilder-360/Rental-API/ent"
	"github.com/TechBuilder-360/Rental-API/ent/provider"
	"github.com/TechBuilder-360/Rental-API/ent/service"
	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/pkg/log"
)

const (
	// ServiceEmailProvider is the service identifier for the email provider.
	ServiceEmailProvider = "email-provider"

	// ServiceUserIdentityVerification is the service identifier for user identity verification.
	ServiceUserIdentityVerification = "user-identity-verification"
)

// ServiceSeedData defines the structure for initial service entries.
type ServiceSeedData struct {
	Identifier string
	Name       string
	Provider   string
	Disabled   bool
}

// ProviderSeedData defines the structure for initial provider entries.
type ProviderSeedData struct {
	Name   string
	Slug   string
	Active bool
}

// DefaultServices returns the default service configuration records.
func DefaultServices() []ServiceSeedData {
	return []ServiceSeedData{
		{
			Identifier: ServiceEmailProvider,
			Name:       "Email Provider",
			Provider:   "brevo",
			Disabled:   false,
		},
		{
			Identifier: ServiceUserIdentityVerification,
			Name:       "User Identity Verification",
			Provider:   "didit",
			Disabled:   false,
		},
	}
}

// DefaultProviders returns the default provider configuration records.
func DefaultProviders() []ProviderSeedData {
	return []ProviderSeedData{
		{
			Name:   "Brevo",
			Slug:   "brevo",
			Active: true,
		},
		{
			Name:   "Didit",
			Slug:   "didit",
			Active: true,
		},
		{
			Name:   "Postmark",
			Slug:   "postmark",
			Active: true,
		},
	}
}

func seedProviders(ctx context.Context, db *ent.Client) error {
	var builders = make([]*ent.ProviderCreate, 0, len(DefaultProviders()))
	for _, p := range DefaultProviders() {
		if config.IsProduction() && p.Slug == "mock" {
			continue
		}

		builders = append(builders, db.Provider.Create().
			SetName(p.Name).
			SetSlug(p.Slug).
			SetActive(p.Active))
	}

	if len(builders) == 0 {
		return nil
	}

	err := db.Provider.CreateBulk(
		builders...,
	).OnConflict(
		sql.ConflictColumns(provider.FieldSlug),
		sql.DoNothing(),
	).
		Exec(ctx)

	return err
}

func seedServices(ctx context.Context, db *ent.Client) error {
	var builders = make([]*ent.ServiceCreate, 0, len(DefaultServices()))
	for _, s := range DefaultServices() {
		builders = append(builders, db.Service.Create().
			SetIdentifier(s.Identifier).
			SetName(s.Name).
			SetProvider(strings.ToLower(s.Provider)).
			SetDisabled(s.Disabled))
	}

	if len(builders) == 0 {
		return nil
	}

	err := db.Service.CreateBulk(
		builders...,
	).OnConflict(
		sql.ConflictColumns(service.FieldIdentifier),
		sql.DoNothing(),
	).
		Exec(ctx)

	return err
}

// Seed populates the database with initial providers and services.
// It is idempotent and safe to run multiple times.
func Seed(ctx context.Context, client *ent.Client) {
	if client == nil {
		log.Error("ent client cannot be nil")
		return
	}

	errs := make([]string, 0)

	// 1. Seed Providers
	if err := seedProviders(ctx, client); err != nil {
		errs = append(errs, fmt.Errorf("seed providers: %w", err).Error())
	}

	// 2. Seed Services
	if err := seedServices(ctx, client); err != nil {
		errs = append(errs, fmt.Errorf("seed services: %w", err).Error())
	}

	if len(errs) > 0 {
		log.WithField("errors", errs).Error("seeder failed with error")
	}
}
