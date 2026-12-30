package mock

import (
	"strings"

	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/pkg/constant"
	"github.com/TechBuilder-360/Rental-API/pkg/domain/email"
	"github.com/TechBuilder-360/Rental-API/pkg/provider"
)

type mock struct{}

func New() *mock {
	if config.IsProduction() {
		return nil
	}

	return &mock{}
}

func (*mock) Slug() string {
	return strings.ToLower(constant.Mock.String())
}

func (*mock) DisplayName() string {
	return constant.Mock.String()
}

var _ provider.Impl = (*mock)(nil)
var _ email.Email = (*mock)(nil)
