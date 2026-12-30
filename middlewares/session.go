package middlewares

import (
	"net/http"

	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/pkg/util"
	"github.com/gin-gonic/gin"
)

func Session() gin.HandlerFunc {
	return func(c *gin.Context) {

		appName := config.Instance.AppName
		sessionID := util.GenerateReference(appName)

		http.SetCookie(c.Writer, &http.Cookie{
			Name:     appName,
			Value:    sessionID,
			MaxAge:   1800,
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
		})

		c.Next()
	}
}
