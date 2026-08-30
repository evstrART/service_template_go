package nitki

import (
	"context"
	"fmt"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/rest"
)

type MetricsServer struct {
	Port   int
	server *fiber.App
}

func NewMetricsServer(port int) *MetricsServer {
	if port == 0 {
		port = 4000
	}

	s := fiber.New(DefaultFiberConfig)

	rest.InitMetrics()
	s.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	return &MetricsServer{
		Port:   port,
		server: s,
	}
}

func (s *MetricsServer) Run(ctx context.Context) {
	logger.Infof(ctx, "Metrics server was started on :%d", s.Port)
	if err := s.server.Listen(fmt.Sprintf(":%d", s.Port)); err != nil {
		logger.Fatal(ctx, "Metrics server was stopped", logger.ErrorLabel, err)
	}
}

func (s *MetricsServer) Shutdown() error {
	return s.server.Shutdown()
}
