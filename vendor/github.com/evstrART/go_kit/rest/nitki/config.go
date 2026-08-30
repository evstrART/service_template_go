package nitki

import (
	"github.com/gofiber/fiber/v2"

	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/nitki/mw"
)

type Config struct {
	RestConfig   rest.Config
	FiberConfig  fiber.Config
	LoggerConfig mw.LoggerConfig
}

var DefaultFiberConfig = fiber.Config{
	DisableStartupMessage:    true,
	CaseSensitive:            true,
	StrictRouting:            false,
	EnableSplittingOnParsers: true,
	Immutable:                true,
}
