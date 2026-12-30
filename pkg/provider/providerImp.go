package provider

import (
	"strings"
	"sync"
)

// Impl is a provider implementation
type Impl interface {
	DisplayName() string
	Slug() string
}

// Provider is an alias for Impl.
type Provider = Impl

var (
	mutex     = sync.RWMutex{}
	providers = map[string]Impl{}
)

// RegisterProvider registers one or more provider instances into the global registry.
// Only a single instance of each provider slug is retained.
func RegisterProvider(provider ...Impl) {
	mutex.Lock()
	defer mutex.Unlock()

	for _, p := range provider {
		if p != nil {
			providers[strings.ToLower(p.Slug())] = p
		}
	}
}

// GetImpl returns the implementation of a provider i.e. Brevo.
func GetImpl(slug string) (Impl, bool) {
	mutex.RLock()
	defer mutex.RUnlock()

	p, ok := providers[strings.ToLower(slug)]
	return p, ok
}

// GetProviderImpl is an alias for GetImpl.
func GetProviderImpl(slug string) (Impl, bool) {
	return GetImpl(slug)
}

// ConformsTo checks if a provider conforms to a type.
func ConformsTo[T any](p Impl) (T, bool) {
	var result T
	if p == nil {
		return result, false
	}

	if v, ok := p.(T); ok {
		return v, true
	}

	return result, false
}

// GetTypedImpl retrieves a provider by slug and checks if it conforms to type T.
func GetTypedImpl[T any](slug string) (T, bool) {
	impl, ok := GetImpl(slug)
	if !ok {
		var zero T
		return zero, false
	}
	return ConformsTo[T](impl)
}

// GetProviders returns a shallow copy of all registered providers.
func GetProviders() map[string]Impl {
	mutex.RLock()
	defer mutex.RUnlock()

	copied := make(map[string]Impl, len(providers))
	for k, v := range providers {
		copied[k] = v
	}
	return copied
}

// ResetProviders clears all registered providers from the global registry (primarily for testing).
func ResetProviders() {
	mutex.Lock()
	defer mutex.Unlock()

	providers = make(map[string]Impl)
}

// Locator provides an abstraction to retrieve a provider conforming to type T by its slug.
type Locator[T any] interface {
	Get(slug string) (T, bool)
}

// RegistryLocator resolves providers conforming to type T from the global provider registry.
type RegistryLocator[T any] struct{}

// Get retrieves the provider conforming to type T using GetImpl and ConformsTo.
func (RegistryLocator[T]) Get(slug string) (T, bool) {
	return GetTypedImpl[T](slug)
}

// NewLocator returns a new RegistryLocator conforming to Locator[T].
func NewLocator[T any]() Locator[T] {
	return RegistryLocator[T]{}
}

// MapLocator provides an in-memory Locator implementation for testing or isolated environments.
type MapLocator[T any] map[string]T

// Get retrieves the provider conforming to type T from the map.
func (m MapLocator[T]) Get(slug string) (T, bool) {
	v, ok := m[strings.ToLower(slug)]
	return v, ok
}
