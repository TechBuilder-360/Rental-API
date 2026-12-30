package brevo

import (
	"strings"

	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/pkg/constant"
	"github.com/TechBuilder-360/Rental-API/pkg/domain/email"
	"github.com/TechBuilder-360/Rental-API/pkg/provider"
)

type brevo struct {
	config brevoConfig
}

type brevoConfig struct {
	BaseURL string `env:"BREVO_BASE_URL" required:"true"`
	ApiKey  string `env:"BREVO_API_KEY" required:"true"`
}

func (*brevo) Slug() string {
	return strings.ToLower(constant.Brevo.String())
}

func (*brevo) DisplayName() string {
	return constant.Brevo.String()
}

func New() *brevo {
	cfg := brevoConfig{}
	config.Load(&cfg)

	return &brevo{
		config: cfg,
	}
}

var _ provider.Impl = (*brevo)(nil)
var _ email.Email = (*brevo)(nil)
