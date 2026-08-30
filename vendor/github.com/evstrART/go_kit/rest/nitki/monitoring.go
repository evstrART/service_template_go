package nitki

import (
	"github.com/gofiber/fiber/v2"
)

func (s *server) InitMonitoringRoutes(pathPrefix string) {
	s.Router().Fiber().Get(pathPrefix+"/ping", s.ping)
	s.Router().Fiber().Get(pathPrefix+"/liveliness", s.liveliness)
	s.Router().Fiber().Get(pathPrefix+"/readiness", s.readiness)
}

func (s *server) ping(ctx *fiber.Ctx) error {
	return ctx.Status(fiber.StatusOK).SendString("Pong")
}

func (s *server) liveliness(ctx *fiber.Ctx) error {
	return ctx.Status(fiber.StatusOK).JSON(map[string]any{
		"status": "ok",
	})
}

func (s *server) readiness(ctx *fiber.Ctx) error {
	return ctx.Status(fiber.StatusOK).JSON(map[string]any{
		"status": "ok",
	})
}
