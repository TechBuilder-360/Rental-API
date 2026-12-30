package middlewares

import (
	"github.com/TechBuilder-360/Rental-API/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/samber/do/v2"
)

var registeredMiddleWare middleware

type middleware struct {
	Jwt gin.HandlerFunc
}

func InitializeMiddleWares(i do.Injector) {
	authService := do.MustInvoke[auth.IService](i)

	registeredMiddleWare = middleware{
		Jwt: authJWT(authService),
	}
}

func MiddleWare() *middleware {
	return &registeredMiddleWare
}
