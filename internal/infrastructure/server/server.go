package server

import (
	"fmt"
	"log/slog"
	"runtime/debug"

	"order-service/internal/apierrors"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

type Routes interface {
	RegisterRoutes(*gin.RouterGroup)
}

func NewRouter(routes ...Routes) *gin.Engine {
	router := gin.New()

	// LOGGER
	router.Use(gin.Logger())

	// TRACING 
	router.Use(otelgin.Middleware("order-service"))

	// RECOVERY
	router.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		c.Abort()
		cause := fmt.Errorf("panic recovered: %v\n%s", recovered, debug.Stack())
		if c.Writer.Written() {
			slog.Error(
				"request failed",
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
				"status", c.Writer.Status(),
				"error", cause,
			)
			return
		}
		apierrors.Write(c, apierrors.Internal().WithCause(cause))
	}))

	// ERRORS
	router.Use(apierrors.Middleware())

	router.HandleMethodNotAllowed = true
	router.NoRoute(func(c *gin.Context) {
		c.Error(apierrors.NotFound("ROUTE_NOT_FOUND", "route not found"))
	})
	router.NoMethod(func(c *gin.Context) {
		c.Error(apierrors.MethodNotAllowed())
	})

	// ROUTES
	api := router.Group("/api/v1")

	for _, route := range routes {
		route.RegisterRoutes(api)
	}

	return router
}
