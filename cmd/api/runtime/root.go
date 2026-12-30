package runtime

import (
	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/pkg/provider"
	"github.com/TechBuilder-360/Rental-API/pkg/providers/brevo"
	"github.com/TechBuilder-360/Rental-API/pkg/providers/mock"
	"github.com/samber/do/v2"
)

func Register(i do.Injector) {
	if !config.IsProduction() {
		provider.RegisterProvider(
			mock.New(),
		)
	} else {
		provider.RegisterProvider(
			brevo.New(),
		)
	}
}
