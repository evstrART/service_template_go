package rest

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/gofiber/fiber/v2"

	goahttp "goa.design/goa/v3/http"
)

// Server is an HTTP server interface. Implementations can be found in alko & nitki.
type Server interface {
	// Run starts listening port from config, runs server.
	Run(ctx context.Context)
	// Shutdown performs graceful shutdown of the HTTP server.
	Shutdown(ctx context.Context) error
	// Config returns server config.
	Config() Config
	// Router returns router to handle routes. Differs from implementation, check impl docs.
	Router() Router
	InitMonitoringRoutes(pathPrefix string)
}

// Config is a common server config.
type Config struct {
	Host        string
	MetricsPort int
	IsDebug     bool
	IsProfiling bool
	WithOTel    bool
}

// Router returns framework-specific router. If the wrong router is used, panic will be thrown.
type Router interface {
	// Gin returns a gin engine if a framework is Gin
	Gin() *gin.Engine
	// Fiber returns a Fiber App if a framework is Fiber
	Fiber() *fiber.App
	// GoaMuxer returns goahttp.ResolverMuxer if a framework is Goa
	GoaMuxer() goahttp.ResolverMuxer
}
