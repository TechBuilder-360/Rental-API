package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/samber/do/v2"

	"github.com/TechBuilder-360/Rental-API/ent"
	redis "github.com/TechBuilder-360/Rental-API/internal/cache"
	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/pkg/log"
)

const devJWTSecret = "dev-only-insecure-jwt-secret-change-me-0123456789"

type authConfig struct {
	JWTSecret       string        `env:"JWT_SECRET"`
	JWTIssuer       string        `env:"JWT_ISSUER"`
	AccessTokenTTL  time.Duration `env:"JWT_ACCESS_TTL"`
	RefreshTokenTTL time.Duration `env:"JWT_REFRESH_TTL"`
	OTPTTL          time.Duration `env:"OTP_TTL"`
	OTPMaxAttempts  int           `env:"OTP_MAX_ATTEMPTS"`
	OTPResendDelay  time.Duration `env:"OTP_RESEND_DELAY"`
}

func loadAuthConfig() *authConfig {
	cfg := &authConfig{
		JWTIssuer:       "rental-api",
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		OTPTTL:          5 * time.Minute,
		OTPMaxAttempts:  5,
		OTPResendDelay:  60 * time.Second,
	}
	config.Load(cfg)

	if cfg.JWTSecret == "" && config.Instance != nil {
		cfg.JWTSecret = config.Instance.JWTSecret
	}
	if cfg.JWTSecret == "" && (config.Instance == nil || !config.IsProduction()) {
		cfg.JWTSecret = devJWTSecret
	}
	if cfg.JWTIssuer == "" && config.Instance != nil && config.Instance.AppName != "" {
		cfg.JWTIssuer = config.Instance.AppName
	}
	return cfg
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountDisabled    = errors.New("account is disabled")
)

// ValidationError is a user-input error safe to show to clients.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

// Result is returned on successful authentication.
type Result struct {
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
	User                  *ent.User
}

// LoginSendOTP is returned when credentials are valid and an OTP is dispatched.
type LoginSendOTP struct {
	Message          string
	ExpiresInSeconds int
	VerifyEmailOTP   string
}

// SignUpInput is the data required to register with email OTP authentication.
type SignUpInput struct {
	Email     string
	FirstName string
	LastName  string
}

// Service implements passwordless email OTP authentication and JWT/Redis sessions.
type Service struct {
	users    UserStore
	tokens   ITokenManager
	sessions ISessionStore
	otps     IOTPStore
	sendMail func(ctx context.Context, recipientEmail, otp string, ttl ...time.Duration) error
}

// NewService constructs an IService using dependencies from the DI container.
func NewService(i do.Injector) (IService, error) {
	db, err := do.Invoke[*ent.Client](i)
	if err != nil {
		return nil, fmt.Errorf("resolve ent client: %w", err)
	}
	cacheClient, err := do.Invoke[*redis.Client](i)
	if err != nil {
		return nil, fmt.Errorf("resolve redis client: %w", err)
	}

	cfg := loadAuthConfig()
	tokens, err := NewTokenManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL)
	if err != nil {
		return nil, fmt.Errorf("initialize token manager: %w", err)
	}

	rdb := cacheClient.Raw()
	sessions := NewSessionStore(rdb, cfg.RefreshTokenTTL)
	otps := NewOTPStore(rdb, cfg.OTPTTL, cfg.OTPMaxAttempts, cfg.OTPResendDelay)

	svc := &Service{
		users:    NewEntUserStore(db),
		tokens:   tokens,
		sessions: sessions,
		otps:     otps,
		sendMail: sendOTPMail,
	}
	return svc, nil
}

// NewServiceWithDeps constructs an IService with explicit interface dependencies.
func NewServiceWithDeps(
	users UserStore,
	tokens ITokenManager,
	sessions ISessionStore,
	otps IOTPStore,
) IService {
	return &Service{
		users:    users,
		tokens:   tokens,
		sessions: sessions,
		otps:     otps,
	}
}

// SignUp registers a new user and dispatches an email verification OTP.
func (s *Service) SignUp(ctx context.Context, in SignUpInput) (*LoginSendOTP, error) {
	addr, err := NormalizeEmail(in.Email)
	if err != nil {
		return nil, err
	}
	firstName := strings.TrimSpace(in.FirstName)
	lastName := strings.TrimSpace(in.LastName)
	if firstName == "" {
		return nil, &ValidationError{Field: "first_name", Message: "is required"}
	}
	if lastName == "" {
		return nil, &ValidationError{Field: "last_name", Message: "is required"}
	}

	u, err := s.users.Create(ctx, NewUser{
		Email:     addr,
		FirstName: firstName,
		LastName:  lastName,
	})
	if err != nil {
		return nil, err
	}

	res, err := s.sendLoginOTP(ctx, u)
	if err != nil {
		return nil, err
	}

	log.Info("user signed up; OTP sent")
	return res, nil
}

// Login verifies that an active account exists for the email, then generates and sends an OTP.
func (s *Service) Login(ctx context.Context, emailAddr string) (*LoginSendOTP, error) {
	addr, err := NormalizeEmail(emailAddr)
	if err != nil {
		return nil, err
	}

	u, err := s.users.GetByEmail(ctx, addr)
	if errors.Is(err, ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if !u.Active {
		return nil, ErrAccountDisabled
	}

	res, err := s.sendLoginOTP(ctx, u)
	if err != nil {
		return nil, err
	}

	log.Info("login OTP sent")
	return res, nil
}

func (s *Service) sendLoginOTP(ctx context.Context, u *ent.User) (*LoginSendOTP, error) {
	if err := s.otps.AcquireCooldown(ctx, u.Email); err != nil {
		return nil, err
	}

	code, err := s.otps.Issue(ctx, u.Email)
	if err != nil {
		return nil, err
	}

	verifyToken, err := s.tokens.IssueOTPVerifyToken(u.ID, u.Email, s.otps.TTL())
	if err != nil {
		return nil, err
	}

	if s.sendMail != nil {
		if err := s.sendMail(ctx, u.Email, code, s.otps.TTL()); err != nil {
			return nil, fmt.Errorf("dispatch otp email: %w", err)
		}
	}

	return &LoginSendOTP{
		Message:          "Verification code sent to your email",
		ExpiresInSeconds: int(s.otps.TTL().Seconds()),
		VerifyEmailOTP:   verifyToken,
	}, nil
}

// OTPTTL returns how long issued codes are valid.
func (s *Service) OTPTTL() time.Duration { return s.otps.TTL() }

// VerifyEmailOTP validates the verification token and OTP code, then starts a session.
// A valid code also marks the email as verified.
func (s *Service) VerifyEmailOTP(ctx context.Context, verifyOTPToken, code string) (*Result, error) {
	claims, err := s.tokens.ParseOTPVerifyToken(strings.TrimSpace(verifyOTPToken))
	if err != nil {
		return nil, ErrInvalidToken
	}

	addr, err := NormalizeEmail(claims.Email)
	if err != nil {
		return nil, ErrOTPInvalid
	}
	if err := s.otps.Verify(ctx, addr, strings.TrimSpace(code)); err != nil {
		return nil, err
	}

	u, err := s.users.GetByEmail(ctx, addr)
	if errors.Is(err, ErrUserNotFound) {
		return nil, ErrOTPInvalid
	}
	if err != nil {
		return nil, err
	}
	if uid, err := claims.UserID(); err != nil || u.ID != uid {
		return nil, ErrInvalidToken
	}
	if !u.Active {
		return nil, ErrAccountDisabled
	}
	if !u.EmailVerified {
		if err := s.users.MarkEmailVerified(ctx, u.ID); err != nil {
			return nil, err
		}
		u.EmailVerified = true
	}

	return s.startSession(ctx, u)
}

// Refresh exchanges a refresh token for a new access token and a new refresh token.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (*Result, error) {
	sess, newRefresh, err := s.sessions.Rotate(ctx, refreshToken)
	if err != nil {
		return nil, err
	}
	u, err := s.users.GetByID(ctx, sess.UserID)
	if errors.Is(err, ErrUserNotFound) || (err == nil && !u.Active) {
		_ = s.sessions.Revoke(ctx, sess.ID, sess.UserID)
		return nil, ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, err
	}

	access, accessExp, err := s.tokens.IssueAccessToken(u.ID, u.Email, sess.ID)
	if err != nil {
		return nil, err
	}
	return &Result{
		AccessToken: access, AccessTokenExpiresAt: accessExp,
		RefreshToken: newRefresh, RefreshTokenExpiresAt: time.Now().Add(s.sessions.TTL()),
		User: u,
	}, nil
}

// Logout revokes the caller's current session.
func (s *Service) Logout(ctx context.Context) error {
	p, ok := PrincipalFromContext(ctx)
	if !ok {
		return ErrUnauthenticated
	}
	return s.sessions.Revoke(ctx, p.Claims.SessionID, p.UserID)
}

// CurrentUser loads the authenticated user.
func (s *Service) CurrentUser(ctx context.Context) (*ent.User, error) {
	uid, err := UserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.users.GetByID(ctx, uid)
	if errors.Is(err, ErrUserNotFound) {
		return nil, ErrUnauthenticated
	}
	return u, err
}

// Authenticate verifies an access token and that its session is still active.
func (s *Service) Authenticate(ctx context.Context, token string) (*Principal, error) {
	claims, err := s.tokens.ParseAccessToken(token)
	if err != nil {
		return nil, err
	}
	uid, _ := claims.UserID() // validated in ParseAccessToken
	if err := s.sessions.Validate(ctx, claims.SessionID, uid); err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}
	return &Principal{UserID: uid, Claims: claims}, nil
}

func (s *Service) startSession(ctx context.Context, u *ent.User) (*Result, error) {
	sess, refresh, err := s.sessions.Create(ctx, u.ID, u.Email, RequestMetaFromContext(ctx))
	if err != nil {
		return nil, err
	}
	access, accessExp, err := s.tokens.IssueAccessToken(u.ID, u.Email, sess.ID)
	if err != nil {
		return nil, err
	}
	return &Result{
		AccessToken: access, AccessTokenExpiresAt: accessExp,
		RefreshToken: refresh, RefreshTokenExpiresAt: sess.CreatedAt.Add(s.sessions.TTL()),
		User: u,
	}, nil
}

// NormalizeEmail trims and lower-cases an email and validates its format.
func NormalizeEmail(raw string) (string, error) {
	addr := strings.ToLower(strings.TrimSpace(raw))
	parsed, err := mail.ParseAddress(addr)
	if err != nil || parsed.Address != addr || len(addr) > 254 {
		return "", &ValidationError{Field: "email", Message: "is not a valid email address"}
	}
	return addr, nil
}
