package runtime

import (
	"github.com/TechBuilder-360/Rental-API/internal/auth"
	"github.com/samber/do/v2"
)

func initializeService(i do.Injector) {
	do.Provide(i, auth.NewService)
}

type RegisteredService struct {
	Auth auth.IService
}

// NewRegisteredService initializes and returns a new instance of the RegisteredService struct.
func NewRegisteredService(i do.Injector) *RegisteredService {
	return &RegisteredService{
		Auth: do.MustInvoke[auth.IService](i),
	}
}
