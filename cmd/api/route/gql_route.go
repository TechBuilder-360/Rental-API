package route

import (
	"context"
	stderrors "errors"
	"runtime/debug"

	"github.com/TechBuilder-360/Rental-API/cmd/api/runtime"
	"github.com/TechBuilder-360/Rental-API/internal/graph/resolver"
	"github.com/TechBuilder-360/Rental-API/middlewares"
	apperrors "github.com/TechBuilder-360/Rental-API/pkg/errors"
	"github.com/gin-gonic/gin"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/TechBuilder-360/Rental-API/pkg/errors"

	"github.com/TechBuilder-360/Rental-API/pkg/log"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

func initalizeGQLRoute(engine *gin.Engine, basicAuth gin.HandlerFunc) {
	registerGQLRoute(engine, basicAuth, runtime.NewRegisteredService(runtime.GetInjector()))
}

func registerGQLRoute(engine *gin.Engine, basicAuth gin.HandlerFunc, services *runtime.RegisteredService) {
	resolverStruct := resolver.Resolver{
		Services: services,
	}

	gqlHandler := newGQLHandler(resolver.NewExecutableSchema(&resolverStruct), "GraphQL")
	playgroundHandler := playground.Handler("API GraphQL playground", "/api")

	// GraphQL endpoint
	handlers := make([]gin.HandlerFunc, 0, 2)
	if jwtMW := middlewares.MiddleWare().Jwt; jwtMW != nil {
		handlers = append(handlers, jwtMW)
	}
	handlers = append(handlers, func(c *gin.Context) {
		ctx := log.SetLoggerInContext(c.Request.Context())
		gqlHandler.ServeHTTP(c.Writer, c.Request.WithContext(ctx))
	})
	engine.POST("/api", handlers...)

	// GraphQL Playground
	engine.GET("/api", basicAuth, func(c *gin.Context) {
		playgroundHandler.ServeHTTP(c.Writer, c.Request)
	})
}

func newGQLHandler(schema graphql.ExecutableSchema, label string) *handler.Server {
	gqlHandler := handler.New(schema)

	gqlHandler.AddTransport(transport.Options{})
	gqlHandler.AddTransport(transport.GET{})
	gqlHandler.AddTransport(transport.POST{})

	gqlHandler.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	gqlHandler.Use(extension.Introspection{})
	gqlHandler.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	gqlHandler.SetRecoverFunc(func(ctx context.Context, err interface{}) error {
		log.WithError(err).WithField("trace", debug.Stack()).Error("%s panic recovered", label)
		return gqlerror.Errorf("internal server error")
	})

	gqlHandler.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
		var safe *apperrors.SafeError
		if stderrors.As(err, &safe) {
			log.WithError(safe).Error("%s error presenter", label)
			return &gqlerror.Error{
				Message: apperrors.SanitizeMessage(safe.Message),
				Extensions: map[string]any{
					"code": string(safe.Code),
				},
			}
		}

		var gqlErr *gqlerror.Error
		if stderrors.As(err, &gqlErr) {
			log.WithError(gqlErr).Error("%s error presenter", label)
			return &gqlerror.Error{
				Message: apperrors.SanitizeMessage(gqlErr.Message),
				Extensions: map[string]any{
					"code": string(errors.ErrFailed),
				},
			}
		}

		log.WithError(err).Error("%s error presenter", label)
		if apperrors.IsDBError(err) {
			return &gqlerror.Error{
				Message: "request failed",
				Extensions: map[string]any{
					"code": string(errors.ErrFailed),
				},
			}
		}

		res := graphql.DefaultErrorPresenter(ctx, err)
		if res != nil && apperrors.IsDBErrorMessage(res.Message) {
			res.Message = "request failed"
		}
		return res
	})

	return gqlHandler
}
