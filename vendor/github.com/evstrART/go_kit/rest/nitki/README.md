# Fiber Web Server

This package is a wrapper for fiber.App

## Middlewares

- Auth middleware
- Request logger middleware
- RequestID middleware

## Example

```go
func main() {
	logger.SetDebugLogger("kc_some_service", true)

	// create new nitki server instance
	// provide configs for your server
	s := nitki.New(nitki.Config{
		// generic config for a server
		RestConfig: rest.Config{
			Port:        5050,
			MetricsPort: 4040,
			IsDebug:     true,
			IsProfiling: false,
		},
		// config for fiber
		FiberConfig: nitki.DefaultFiberConfig,
		// request logger config
		LoggerConfig: loggermw.DebugConfig,
	})

	// init routes for monitoring
	s.InitMonitoringRoutes("service/api/v1/")

	// define your endpoints via Router()
	s.Router().Get("/sew", func(c *fiber.Ctx) error {
		return c.JSON(map[string]string{"Answer": "Here is your sewing kit: 🧵🪡🧶✂️"})
	})

	s.Run(context.Background())
}
```