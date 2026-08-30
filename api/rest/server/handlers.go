package server

import "github.com/gofiber/fiber/v2"

// TODO: remove it
func (r *Resolver) ping(ctx *fiber.Ctx) error {
	return ctx.SendString("ping")
}
