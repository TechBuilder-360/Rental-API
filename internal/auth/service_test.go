package auth

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/samber/do/v2"

	"github.com/TechBuilder-360/Rental-API/ent"
	redis "github.com/TechBuilder-360/Rental-API/internal/cache"
)

type mockUserStore struct {
	users map[string]*ent.User
	byID  map[uuid.UUID]*ent.User
}

func newMockUserStore() *mockUserStore {
	return &mockUserStore{
		users: make(map[string]*ent.User),
		byID:  make(map[uuid.UUID]*ent.User),
	}
}

func (m *mockUserStore) Create(_ context.Context, u NewUser) (*ent.User, error) {
	if _, exists := m.users[u.Email]; exists {
		return nil, ErrAccountExists
	}
	created := &ent.User{
		ID:        uuid.New(),
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Active:    true,
	}
	m.users[u.Email] = created
	m.byID[created.ID] = created
	return created, nil
}

func (m *mockUserStore) GetByEmail(_ context.Context, email string) (*ent.User, error) {
	u, ok := m.users[email]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (m *mockUserStore) GetByID(_ context.Context, id uuid.UUID) (*ent.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (m *mockUserStore) MarkEmailVerified(_ context.Context, id uuid.UUID) error {
	if u, ok := m.byID[id]; ok {
		u.EmailVerified = true
	}
	return nil
}

type mockOTPStore struct {
	ttl   time.Duration
	codes map[string]string
}

func (m *mockOTPStore) TTL() time.Duration                               { return m.ttl }
func (m *mockOTPStore) AcquireCooldown(_ context.Context, _ string) error { return nil }
func (m *mockOTPStore) Issue(_ context.Context, email string) (string, error) {
	code := "123456"
	m.codes[email] = code
	return code, nil
}
func (m *mockOTPStore) Verify(_ context.Context, email, code string) error {
	if m.codes[email] != code {
		return ErrOTPInvalid
	}
	delete(m.codes, email)
	return nil
}

type mockSessionStore struct {
	ttl      time.Duration
	sessions map[string]*Session
}

func (m *mockSessionStore) TTL() time.Duration { return m.ttl }
func (m *mockSessionStore) Create(_ context.Context, userID uuid.UUID, email string, meta SessionMeta) (*Session, string, error) {
	sid := uuid.NewString()
	sess := &Session{
		ID:        sid,
		UserID:    userID,
		Email:     email,
		UserAgent: meta.UserAgent,
		IP:        meta.IP,
		CreatedAt: time.Now().UTC(),
	}
	m.sessions[sid] = sess
	return sess, sid + ".secret", nil
}
func (m *mockSessionStore) Validate(_ context.Context, sessionID string, userID uuid.UUID) error {
	sess, ok := m.sessions[sessionID]
	if !ok || sess.UserID != userID {
		return ErrSessionNotFound
	}
	return nil
}
func (m *mockSessionStore) Rotate(_ context.Context, refreshToken string) (*Session, string, error) {
	return nil, "", ErrInvalidRefreshToken
}
func (m *mockSessionStore) Get(_ context.Context, sessionID string) (*Session, error) {
	sess, ok := m.sessions[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	return sess, nil
}
func (m *mockSessionStore) Revoke(_ context.Context, sessionID string, _ uuid.UUID) error {
	delete(m.sessions, sessionID)
	return nil
}

func TestService_InterfaceFlow(t *testing.T) {
	users := newMockUserStore()
	tokens, err := NewTokenManager("a-very-long-secret-key-that-is-at-least-32-bytes", "rental-api", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewTokenManager: %v", err)
	}
	otps := &mockOTPStore{ttl: 5 * time.Minute, codes: make(map[string]string)}
	sessions := &mockSessionStore{ttl: 24 * time.Hour, sessions: make(map[string]*Session)}

	var svc IService = NewServiceWithDeps(users, tokens, sessions, otps)
	ctx := context.Background()

	// Sign up dispatches OTP and returns verify token
	signUpRes, err := svc.SignUp(ctx, SignUpInput{
		Email:     "jane@example.com",
		FirstName: "Jane",
		LastName:  "Doe",
	})
	if err != nil {
		t.Fatalf("SignUp failed: %v", err)
	}
	if signUpRes.VerifyEmailOTP == "" {
		t.Fatal("expected non-empty verify email otp token")
	}

	// Verify OTP starts session and marks email verified
	authRes, err := svc.VerifyEmailOTP(ctx, signUpRes.VerifyEmailOTP, "123456")
	if err != nil {
		t.Fatalf("VerifyEmailOTP failed: %v", err)
	}
	if authRes.AccessToken == "" || !authRes.User.EmailVerified {
		t.Fatalf("expected access token and verified user, got %+v", authRes)
	}

	// Authenticate + CurrentUser + Logout
	principal, err := svc.Authenticate(ctx, authRes.AccessToken)
	if err != nil {
		t.Fatalf("Authenticate failed: %v", err)
	}
	authCtx := WithPrincipal(ctx, principal)
	me, err := svc.CurrentUser(authCtx)
	if err != nil || me.ID != authRes.User.ID {
		t.Fatalf("CurrentUser failed: user=%v err=%v", me, err)
	}
	if err := svc.Logout(authCtx); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	if _, err := svc.Authenticate(ctx, authRes.AccessToken); err != ErrInvalidToken {
		t.Errorf("expected ErrInvalidToken after logout, got %v", err)
	}
}

func TestNewService_DI(t *testing.T) {
	injector := do.New()
	do.ProvideValue(injector, &ent.Client{})
	do.ProvideValue(injector, &redis.Client{})
	do.Provide(injector, NewService)

	svc, err := do.Invoke[IService](injector)
	if err != nil {
		t.Fatalf("do.Invoke[IService] failed: %v", err)
	}
	if svc == nil {
		t.Fatal("expected non-nil IService from DI container")
	}
}
