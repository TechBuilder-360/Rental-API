package route

import (
	"net/http"

	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/gin-gonic/gin"
)

func InitializeRoutes(engine *gin.Engine) {
	engine.GET("/", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusOK)
	})

	engine.GET("/health", func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusOK, gin.H{
			"message": "Server is up 🚀",
		})
	})

	basicAuth := gin.BasicAuth(gin.Accounts{
		config.Instance.BasicUsername: config.Instance.BasicPassword,
	})

	// initializeRestAPI(engine)
	initalizeGQLRoute(engine, basicAuth)
	// initializeAdminGQLRoute(engine, basicAuth)
	// initializeAsynqServer(engine, basicAuth)
}
