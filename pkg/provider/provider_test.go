package provider

import (
	"testing"
)

type mockProviderImpl struct {
	slug string
	name string
}

func (m *mockProviderImpl) Slug() string        { return m.slug }
func (m *mockProviderImpl) DisplayName() string { return m.name }

type customFeature interface {
	DoFeature() string
}

type featureProvider struct {
	mockProviderImpl
}

func (f *featureProvider) DoFeature() string {
	return "feature-done"
}

func TestProviderRegistry(t *testing.T) {
	ResetProviders()

	p1 := &mockProviderImpl{slug: "brevo", name: "Brevo"}
	p2 := &featureProvider{mockProviderImpl{slug: "didit", name: "Didit"}}

	RegisterProvider(p1, p2)

	// 1. GetImpl returns (Impl, bool)
	impl, ok := GetImpl("brevo")
	if !ok {
		t.Fatal("expected brevo to be found via GetImpl")
	}
	if impl.DisplayName() != "Brevo" {
		t.Errorf("expected Brevo, got %s", impl.DisplayName())
	}

	// Case-insensitive lookup via GetImpl
	impl, ok = GetImpl("BREVO")
	if !ok {
		t.Fatal("expected BREVO case-insensitive lookup to succeed")
	}
	if impl.DisplayName() != "Brevo" {
		t.Errorf("expected Brevo, got %s", impl.DisplayName())
	}

	// 2. ConformsTo[T](p Impl) checks if provider conforms to type T
	feat, ok := ConformsTo[customFeature](p2)
	if !ok {
		t.Fatal("expected p2 to conform to customFeature")
	}
	if feat.DoFeature() != "feature-done" {
		t.Errorf("unexpected feature result: %s", feat.DoFeature())
	}

	// 3. Combined flow: GetImpl -> ConformsTo
	impl, ok = GetImpl("didit")
	if !ok {
		t.Fatal("expected didit implementation")
	}
	feat, ok = ConformsTo[customFeature](impl)
	if !ok {
		t.Fatal("expected didit to conform to customFeature")
	}
	if feat.DoFeature() != "feature-done" {
		t.Errorf("unexpected feature result: %s", feat.DoFeature())
	}

	// Non-conforming type
	impl, ok = GetImpl("brevo")
	if !ok {
		t.Fatal("expected brevo implementation")
	}
	_, ok = ConformsTo[customFeature](impl)
	if ok {
		t.Error("expected brevo to not conform to customFeature")
	}

	// Missing provider
	_, ok = GetImpl("unknown-provider")
	if ok {
		t.Error("expected unknown-provider to not be found")
	}

	// GetProviders count
	all := GetProviders()
	if len(all) != 2 {
		t.Errorf("expected 2 registered providers, got %d", len(all))
	}
}

func TestLocatorInterface(t *testing.T) {
	ResetProviders()

	p := &featureProvider{mockProviderImpl{slug: "didit", name: "Didit"}}
	RegisterProvider(p)

	// Test RegistryLocator via Locator interface
	var loc Locator[customFeature] = NewLocator[customFeature]()
	feat, ok := loc.Get("didit")
	if !ok {
		t.Fatal("expected to locate didit customFeature via Locator interface")
	}
	if feat.DoFeature() != "feature-done" {
		t.Errorf("unexpected feature output: %s", feat.DoFeature())
	}

	// Test case-insensitivity on locator
	feat, ok = loc.Get("DIDIT")
	if !ok {
		t.Fatal("expected case-insensitive lookup via Locator interface")
	}

	// Test MapLocator
	mapLoc := MapLocator[customFeature]{
		"mock": &featureProvider{mockProviderImpl{slug: "mock", name: "Mock"}},
	}
	var testLoc Locator[customFeature] = mapLoc
	feat, ok = testLoc.Get("MOCK")
	if !ok {
		t.Fatal("expected to locate mock via MapLocator")
	}
	if feat.DoFeature() != "feature-done" {
		t.Errorf("unexpected feature output: %s", feat.DoFeature())
	}

	// Test ResetProviders
	ResetProviders()
	_, ok = loc.Get("didit")
	if ok {
		t.Error("expected didit to be removed after ResetProviders")
	}
}
