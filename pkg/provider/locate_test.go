package provider

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/TechBuilder-360/Rental-API/ent"
)

type fakeTableData struct {
	services  map[string]fakeServiceRow
	providers map[string]fakeProviderRow
}

type fakeServiceRow struct {
	id         string
	identifier string
	name       string
	provider   string
	disabled   bool
}

type fakeProviderRow struct {
	id     string
	name   string
	slug   string
	active bool
}

var (
	fakeDriverOnce sync.Once
	fakeStoreMu    sync.RWMutex
	fakeStore      = &fakeTableData{}
)

type fakeSQLDriver struct{}

func (fakeSQLDriver) Open(_ string) (driver.Conn, error) { return fakeConn{}, nil }

type fakeConn struct{}

func (fakeConn) Prepare(_ string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (fakeConn) Close() error                          { return nil }
func (fakeConn) Begin() (driver.Tx, error)             { return nil, errors.New("not implemented") }

func (fakeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	fakeStoreMu.RLock()
	defer fakeStoreMu.RUnlock()

	now := time.Now().UTC()
	var arg string
	if len(args) > 0 {
		if s, ok := args[0].Value.(string); ok {
			arg = s
		}
	}

	switch {
	case strings.Contains(query, `"services"`):
		cols := []string{"id", "created_at", "updated_at", "identifier", "name", "provider", "disabled"}
		if row, ok := fakeStore.services[arg]; ok {
			return &fakeRows{
				cols: cols,
				data: [][]driver.Value{{row.id, now, now, row.identifier, row.name, row.provider, row.disabled}},
			}, nil
		}
		return &fakeRows{cols: cols}, nil

	case strings.Contains(query, `"providers"`):
		cols := []string{"id", "created_at", "updated_at", "name", "slug", "active"}
		if row, ok := fakeStore.providers[arg]; ok {
			return &fakeRows{
				cols: cols,
				data: [][]driver.Value{{row.id, now, now, row.name, row.slug, row.active}},
			}, nil
		}
		return &fakeRows{cols: cols}, nil

	default:
		return &fakeRows{}, nil
	}
}

type fakeRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeRows) Columns() []string { return r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func newFakeEntClient(t *testing.T, data *fakeTableData) *ent.Client {
	t.Helper()
	fakeDriverOnce.Do(func() {
		sql.Register("fake_ent_locate", fakeSQLDriver{})
	})

	fakeStoreMu.Lock()
	fakeStore = data
	fakeStoreMu.Unlock()

	db, err := sql.Open("fake_ent_locate", "")
	if err != nil {
		t.Fatalf("open fake db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	drv := entsql.OpenDB(dialect.Postgres, db)
	return ent.NewClient(ent.Driver(drv))
}

func TestLocate(t *testing.T) {
	ctx := context.Background()

	client := newFakeEntClient(t, &fakeTableData{
		services: map[string]fakeServiceRow{
			"email-provider": {
				id:         uuid.NewString(),
				identifier: "email-provider",
				name:       "Email Provider",
				provider:   "Brevo",
				disabled:   false,
			},
			"disabled-service": {
				id:         uuid.NewString(),
				identifier: "disabled-service",
				name:       "Disabled",
				provider:   "brevo",
				disabled:   true,
			},
			"unconfigured-service": {
				id:         uuid.NewString(),
				identifier: "unconfigured-service",
				name:       "Unconfigured",
				provider:   "",
				disabled:   false,
			},
			"inactive-provider-service": {
				id:         uuid.NewString(),
				identifier: "inactive-provider-service",
				name:       "Inactive Provider Service",
				provider:   "postmark",
				disabled:   false,
			},
			"missing-provider-service": {
				id:         uuid.NewString(),
				identifier: "missing-provider-service",
				name:       "Missing Provider Service",
				provider:   "unknown",
				disabled:   false,
			},
		},
		providers: map[string]fakeProviderRow{
			"brevo": {
				id:     uuid.NewString(),
				name:   "Brevo",
				slug:   "brevo",
				active: true,
			},
			"postmark": {
				id:     uuid.NewString(),
				name:   "Postmark",
				slug:   "postmark",
				active: false,
			},
		},
	})

	// 1. Success: active service and active provider returns normalized slug
	slug, err := Locate(ctx, client, "email-provider")
	if err != nil {
		t.Fatalf("expected Locate to succeed, got %v", err)
	}
	if slug != "brevo" {
		t.Errorf("expected slug brevo, got %s", slug)
	}

	// 2. Service not found
	if _, err := Locate(ctx, client, "does-not-exist"); !errors.Is(err, ErrServiceNotFound) {
		t.Errorf("expected ErrServiceNotFound, got %v", err)
	}

	// 3. Service disabled
	if _, err := Locate(ctx, client, "disabled-service"); !errors.Is(err, ErrServiceDisabled) {
		t.Errorf("expected ErrServiceDisabled, got %v", err)
	}

	// 4. Service has no provider configured
	if _, err := Locate(ctx, client, "unconfigured-service"); !errors.Is(err, ErrProviderNotSet) {
		t.Errorf("expected ErrProviderNotSet, got %v", err)
	}

	// 5. Provider inactive
	if _, err := Locate(ctx, client, "inactive-provider-service"); !errors.Is(err, ErrProviderInactive) {
		t.Errorf("expected ErrProviderInactive, got %v", err)
	}

	// 6. Provider not found
	if _, err := Locate(ctx, client, "missing-provider-service"); !errors.Is(err, ErrProviderNotFound) {
		t.Errorf("expected ErrProviderNotFound, got %v", err)
	}

	// 7. Nil DB client
	if _, err := Locate(ctx, nil, "email-provider"); err == nil {
		t.Error("expected error for nil db client")
	}
}

func TestLocateImpl(t *testing.T) {
	ctx := context.Background()
	ResetProviders()
	t.Cleanup(ResetProviders)

	client := newFakeEntClient(t, &fakeTableData{
		services: map[string]fakeServiceRow{
			"email-provider": {
				id:         uuid.NewString(),
				identifier: "email-provider",
				name:       "Email Provider",
				provider:   "brevo",
				disabled:   false,
			},
		},
		providers: map[string]fakeProviderRow{
			"brevo": {
				id:     uuid.NewString(),
				name:   "Brevo",
				slug:   "brevo",
				active: true,
			},
		},
	})

	// Unregistered implementation
	if _, err := LocateImpl[customFeature](ctx, client, "email-provider"); !errors.Is(err, ErrProviderNotLoaded) {
		t.Fatalf("expected ErrProviderNotLoaded, got %v", err)
	}

	// Non-conforming implementation
	RegisterProvider(&mockProviderImpl{slug: "brevo", name: "Brevo"})
	if _, err := LocateImpl[customFeature](ctx, client, "email-provider"); !errors.Is(err, ErrNotConforming) {
		t.Fatalf("expected ErrNotConforming, got %v", err)
	}

	// Conforming implementation
	RegisterProvider(&featureProvider{mockProviderImpl{slug: "brevo", name: "Brevo"}})
	feat, err := LocateImpl[customFeature](ctx, client, "email-provider")
	if err != nil {
		t.Fatalf("expected LocateImpl to succeed, got %v", err)
	}
	if feat.DoFeature() != "feature-done" {
		t.Errorf("unexpected result: %s", feat.DoFeature())
	}
}
