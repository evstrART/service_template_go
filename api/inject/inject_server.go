package inject

import (
	"github.com/google/wire"
	"github.com/urfave/cli/v2"

	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/nitki"
	"github.com/evstrART/go_kit/rest/nitki/mw"

	"service_tpl_go/api/rest/server"
)

// wire set for loading the server.
var serverSet = wire.NewSet( //nolint // wire usage
	provideFiber,
	server.NewResolver,
)

func provideFiber(c *cli.Context) rest.Server {
	return nitki.New(
		nitki.Config{
			RestConfig: rest.Config{
				Host:        c.String("server-host"),
				MetricsPort: c.Int("server-metrics-port"),
				IsDebug:     c.Bool("server-debug"),
				IsProfiling: c.Bool("server-profiling"),
			},
			FiberConfig:  nitki.DefaultFiberConfig,
			LoggerConfig: mw.LoggerDebugConfig,
		},
	)
}
