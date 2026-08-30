package mw

import (
	"context"

	"github.com/gofiber/fiber/v2"

	"github.com/evstrART/go_kit/logger"
)

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		headers := c.GetReqHeaders()["X-Request-Id"]
		if len(headers) != 0 {
			c.SetUserContext(context.WithValue(c.UserContext(), logger.RequestIDKey, headers[0]))
		}

		headers = c.GetReqHeaders()["X-Trace-Id"]
		if len(headers) != 0 {
			c.SetUserContext(context.WithValue(c.UserContext(), logger.TraceIDKey, headers[0]))
		}

		headers = c.GetReqHeaders()["X-Package-Id"]
		if len(headers) != 0 {
			c.SetUserContext(context.WithValue(c.UserContext(), logger.PackageIDKey, headers[0]))
		}

		return c.Next()
	}
}
