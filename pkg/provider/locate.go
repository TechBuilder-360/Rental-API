package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/TechBuilder-360/Rental-API/ent"
	providerEnt "github.com/TechBuilder-360/Rental-API/ent/provider"
	"github.com/TechBuilder-360/Rental-API/ent/service"
)

var (
	ErrServiceNotFound   = errors.New("service not found")
	ErrServiceDisabled   = errors.New("service is disabled")
	ErrProviderNotSet    = errors.New("service has no provider configured")
	ErrProviderNotFound  = errors.New("provider not found")
	ErrProviderInactive  = errors.New("provider is inactive")
	ErrProviderNotLoaded = errors.New("provider implementation not registered")
	ErrNotConforming     = errors.New("provider does not conform to requested interface")
)

// Locate finds an enabled service by its identifier, verifies that its configured
// provider exists and is active, and returns the active provider's slug (identifier).
func Locate(ctx context.Context, db *ent.Client, serviceIdentifier string) (string, error) {
	if db == nil {
		return "", errors.New("ent client is required")
	}

	identifier := strings.TrimSpace(serviceIdentifier)
	if identifier == "" {
		return "", fmt.Errorf("%w: empty identifier", ErrServiceNotFound)
	}

	svc, err := db.Service.Query().
		Where(service.IdentifierEQ(identifier)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", fmt.Errorf("%w: %s", ErrServiceNotFound, identifier)
		}
		return "", fmt.Errorf("query service %s: %w", identifier, err)
	}
	if svc.Disabled {
		return "", fmt.Errorf("%w: %s", ErrServiceDisabled, identifier)
	}

	providerSlug := strings.ToLower(strings.TrimSpace(svc.Provider))
	if providerSlug == "" {
		return "", fmt.Errorf("%w: %s", ErrProviderNotSet, identifier)
	}

	prov, err := db.Provider.Query().
		Where(providerEnt.SlugEQ(providerSlug)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return "", fmt.Errorf("%w: %s", ErrProviderNotFound, providerSlug)
		}
		return "", fmt.Errorf("query provider %s: %w", providerSlug, err)
	}
	if !prov.Active {
		return "", fmt.Errorf("%w: %s", ErrProviderInactive, providerSlug)
	}

	return strings.ToLower(prov.Slug), nil
}

// LocateImpl locates the active provider slug for serviceIdentifier via Locate
// and resolves the registered implementation conforming to T.
func LocateImpl[T any](ctx context.Context, db *ent.Client, serviceIdentifier string) (T, error) {
	var zero T

	slug, err := Locate(ctx, db, serviceIdentifier)
	if err != nil {
		return zero, err
	}

	impl, ok := GetImpl(slug)
	if !ok {
		return zero, fmt.Errorf("%w: %s", ErrProviderNotLoaded, slug)
	}

	typed, ok := ConformsTo[T](impl)
	if !ok {
		return zero, fmt.Errorf("%w: %s", ErrNotConforming, slug)
	}

	return typed, nil
}
