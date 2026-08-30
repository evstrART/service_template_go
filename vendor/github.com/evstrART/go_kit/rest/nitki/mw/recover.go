package mw

import (
	"runtime/debug"

	"github.com/gofiber/fiber/v2"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/web"
)

func Recover() fiber.Handler {
	// from fiber realization
	return func(c *fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf(c.UserContext(), logger.P0, "panic from handler: %v stack: %v", r, string(debug.Stack()))
				c.Status(fiber.StatusInternalServerError).JSON( //nolint // no way to return status
					web.ErrorResponse(
						web.InternalErrorCode,
						nil,
						nil,
					),
				)
			}
		}()

		// Return err if exist, else move to next handler
		return c.Next()
	}
}
