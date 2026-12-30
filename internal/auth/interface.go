package auth

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/TechBuilder-360/Rental-API/ent"
)

// IService defines the authentication service contract used across resolvers,
// middlewares, and dependency injection.
type IService interface {
	SignUp(ctx context.Context, in SignUpInput) (*LoginSendOTP, error)
	Login(ctx context.Context, emailAddr string) (*LoginSendOTP, error)
	OTPTTL() time.Duration
	VerifyEmailOTP(ctx context.Context, verifyOTPToken, code string) (*Result, error)
	Refresh(ctx context.Context, refreshToken string) (*Result, error)
	Logout(ctx context.Context) error
	CurrentUser(ctx context.Context) (*ent.User, error)
	Authenticate(ctx context.Context, token string) (*Principal, error)
}

// ITokenManager defines the JWT signing and verification contract.
type ITokenManager interface {
	AccessTTL() time.Duration
	IssueAccessToken(userID uuid.UUID, email, sessionID string) (string, time.Time, error)
	ParseAccessToken(token string) (*Claims, error)
	IssueOTPVerifyToken(userID uuid.UUID, email string, ttl time.Duration) (string, error)
	ParseOTPVerifyToken(token string) (*OTPVerifyClaims, error)
}

// ISessionStore defines the Redis-backed session persistence contract.
type ISessionStore interface {
	TTL() time.Duration
	Create(ctx context.Context, userID uuid.UUID, email string, meta SessionMeta) (*Session, string, error)
	Validate(ctx context.Context, sessionID string, userID uuid.UUID) error
	Rotate(ctx context.Context, refreshToken string) (*Session, string, error)
	Get(ctx context.Context, sessionID string) (*Session, error)
	Revoke(ctx context.Context, sessionID string, userID uuid.UUID) error
}

// IOTPStore defines the one-time password issuance and verification contract.
type IOTPStore interface {
	TTL() time.Duration
	AcquireCooldown(ctx context.Context, email string) error
	Issue(ctx context.Context, email string) (string, error)
	Verify(ctx context.Context, email, code string) error
}

// Compile-time checks ensuring concrete implementations satisfy their interfaces.
var (
	_ IService      = (*Service)(nil)
	_ ITokenManager = (*TokenManager)(nil)
	_ ISessionStore = (*SessionStore)(nil)
	_ IOTPStore     = (*OTPStore)(nil)
	_ UserStore     = (*EntUserStore)(nil)
)
