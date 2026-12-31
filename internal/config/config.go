package config

import (
	"strings"

	"go.deanishe.net/env"
)

var Instance *baseConfig

func Load(conf interface{}) interface{} {
	if err := env.Bind(conf); err != nil {
		panic(err.Error())
	}

	return conf
}

type baseConfig struct {
	Port        string `env:"PORT"`
	BaseURL     string `env:"BASE_URL"`
	AppName     string `env:"APP_NAME"`
	Environment string `env:"ENVIRONMENT"`
	JWTSecret   string `env:"JWT_SECRET"`
	OTPTTLs     int    `env:"OTP_TTL"`
	LogLevel    string `env:"LOG_LEVEL"`
	Namespace   string `env:"NAMESPACE"`

	BasicUsername string `env:"BASIC_USERNAME"`
	BasicPassword string `env:"BASIC_PASSWORD"`
}

// type AuthConfig struct {
// 	// JWTSecret signs access tokens (HS256). Must be at least 32 bytes.
// 	JWTSecret       string
// 	JWTIssuer       string
// 	AccessTokenTTL  time.Duration
// 	RefreshTokenTTL time.Duration
// 	BcryptCost      int
// 	OTPTTL          time.Duration
// 	OTPMaxAttempts  int
// 	OTPResendDelay  time.Duration
// }

// type EmailConfig struct {
// 	// Provider is "brevo", "postmark", or "log" (log only prints emails; for local development).
// 	Provider              string
// 	From                  string
// 	FromName              string
// 	BrevoAPIKey           string
// 	PostmarkServerToken   string
// 	PostmarkMessageStream string
// }

// devJWTSecret is only used when APP_ENV=development and JWT_SECRET is unset.
// const devJWTSecret = "dev-only-insecure-jwt-secret-change-me-0123456789"

func IsProduction() bool {
	return strings.ToLower(Instance.Environment) == "production"
}

func LoadBaseConfiguration() {
	c := &baseConfig{
		OTPTTLs:   15,
		LogLevel:  "debug",
		Namespace: "default",
	}
	if err := env.Bind(c); err != nil {
		panic(err.Error())
	}

	Instance = c
}
