package nitki

import (
	"context"
	"fmt"

	"github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/pprof"
	"go.opentelemetry.io/otel/attribute"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/nitki/mw"
)

type server struct {
	app           *fiber.App
	metricsServer *MetricsServer
	config        rest.Config
	router        rest.Router
}

// New returns new server with Fiber.
func New(cfg Config) (srv rest.Server) {
	var appConfig = cfg.FiberConfig

	appConfig.ProxyHeader = fiber.HeaderXForwardedFor

	// Debug level declarations
	if cfg.RestConfig.IsDebug {
		appConfig.DisableStartupMessage = false
	}

	s := &server{
		app:           fiber.New(appConfig),
		config:        cfg.RestConfig,
		metricsServer: NewMetricsServer(cfg.RestConfig.MetricsPort),
	}

	s.router = newRouter(s.app)

	if cfg.RestConfig.IsDebug {
		// specify origin to avoid CORS error, e.g., http://localhost
		s.app.Use(cors.New(cors.Config{
			AllowOrigins:     "*",
			AllowHeaders:     "*",
			AllowMethods:     "*",
			AllowCredentials: false,
		}))
	}

	logMW := mw.Logger
	if cfg.RestConfig.WithOTel {
		logMW = mw.OTelLogger
	}

	s.app.Use(mw.Recover())
	s.app.Use(mw.RequestID())
	s.app.Use(logMW(cfg.LoggerConfig))
	s.app.Use(
		otelfiber.Middleware(
			otelfiber.WithCustomAttributes(func(ctx *fiber.Ctx) []attribute.KeyValue {
				reqID, ok := ctx.UserContext().Value(logger.RequestIDKey).(string)
				if !ok {
					reqID = "n/a"
				}

				traceID, ok := ctx.UserContext().Value(logger.TraceIDKey).(string)
				if !ok {
					traceID = "n/a"
				}

				return []attribute.KeyValue{
					{Key: "req-id", Value: attribute.StringValue(reqID)},
					{Key: "trace-id", Value: attribute.StringValue(traceID)},
				}
			}),
			otelfiber.WithSpanNameFormatter(func(ctx *fiber.Ctx) string {
				return fmt.Sprintf("%s - %s", ctx.Method(), ctx.Route().Path)
			}),
		),
	)

	return s
}

func (s *server) Run(ctx context.Context) {
	if s.config.IsProfiling {
		s.app.Use(pprof.New())
	}

	if !s.config.WithOTel {
		go s.metricsServer.Run(ctx)
	} else {
		rest.InitOtelMetrics()
	}

	logger.Infof(ctx, "REST server was started on %s", s.config.Host)
	if err := s.app.Listen(s.config.Host); err != nil {
		logger.Fatalf(ctx, "the REST server was stopped: %s", err.Error())
	}
}

func (s *server) Shutdown(ctx context.Context) error {
	if err := s.metricsServer.Shutdown(); err != nil {
		logger.Errorf(ctx, logger.P0, "failed to stop metrics server: %v", err)
	}

	return s.app.Shutdown()
}

func (s *server) Config() rest.Config {
	return s.config
}

func (s *server) Router() rest.Router {
	return s.router
}
