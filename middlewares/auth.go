package middlewares

import (
	"context"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/TechBuilder-360/Rental-API/ent"
	"github.com/TechBuilder-360/Rental-API/internal/auth"
	"github.com/TechBuilder-360/Rental-API/pkg/errors"
)

const (
	UserContextKey     = "user"
	BusinessContextKey = "business"
	RoleContextKey     = "role"
)

// authJWT extracts request metadata and any Bearer access token, attaching the
// authenticated Principal to the request context when valid. Enforcement for
// protected operations is handled downstream (e.g. via the GraphQL @auth directive).
func authJWT(a auth.IService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := auth.WithRequestMeta(c.Request.Context(), auth.SessionMeta{
			UserAgent: c.Request.UserAgent(),
			IP:        c.ClientIP(),
		})

		if authHeader := c.GetHeader("Authorization"); authHeader != "" {
			if token, err := ExtractBearerToken(authHeader); err == nil && token != "" && a != nil {
				if principal, err := a.Authenticate(ctx, token); err == nil {
					ctx = auth.WithPrincipal(ctx, principal)
				}
			}
		}

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func ExtractBearerToken(authHeader string) (string, error) {
	parts := strings.Split(authHeader, " ")

	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", fmt.Errorf("invalid authorization format")
	}

	return parts[1], nil
}

func UserFromContext(ctx context.Context) (*ent.User, error) {
	usr := ctx.Value(UserContextKey)

	user, ok := usr.(*ent.User)
	if !ok {
		return nil, errors.New(errors.ErrNotFound, "user not found")
	}

	return user, nil
}

// func BusinessFromContext(ctx context.Context) (*ent.Business, error) {
// 	business := ctx.Value(BusinessContextKey)

// 	b, ok := business.(*ent.Business)
// 	if !ok {
// 		return nil, errors.New(errors.ErrNotFound, "business not found")
// 	}

// 	return b, nil
// }
