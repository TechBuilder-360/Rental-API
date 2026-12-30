package runtime

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/TechBuilder-360/Rental-API/internal/auth"
	"github.com/TechBuilder-360/Rental-API/pkg/log"
)

// requestLogger logs each HTTP request using zerolog.
func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		if raw := c.Request.URL.RawQuery; raw != "" {
			path += "?" + raw
		}

		c.Next()

		log.
			WithField("method", c.Request.Method).
			WithField("path", path).
			WithField("status", c.Writer.Status()).
			WithField("latency", time.Since(start)).
			WithField("client_ip", c.ClientIP()).
			WithField("size", c.Writer.Size()).
			Info("http request")
	}
}

// recovery recovers from panics and logs them using zerolog.
func recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, err any) {
		log.
			WithError(err).
			WithField("method", c.Request.Method).
			WithField("path", c.Request.URL.Path).
			Error("recovered from panic")
		c.AbortWithStatusJSON(500, gin.H{"error": "request could not be processed"})
	})
}

// authMiddleware extracts Bearer tokens, validates sessions, and injects Principal and client metadata into context.
func authMiddleware(authSvc auth.IService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := auth.WithRequestMeta(c.Request.Context(), auth.SessionMeta{
			UserAgent: c.Request.UserAgent(),
			IP:        c.ClientIP(),
		})

		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if token != "" && authSvc != nil {
				principal, err := authSvc.Authenticate(ctx, token)
				if err == nil {
					ctx = auth.WithPrincipal(ctx, principal)
				}
			}
		}

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
