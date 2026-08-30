package server

import "github.com/urfave/cli/v2"

var cmdFlags = []cli.Flag{
	&cli.BoolFlag{
		Name:    "debug",
		Usage:   "Debug",
		EnvVars: []string{"DEBUG"},
		Value:   false,
	},
	&cli.StringFlag{
		Name:    "server-host",
		Usage:   "server host",
		EnvVars: []string{"SERVER_HOST"},
		Value:   "localhost:8080",
	},
	&cli.BoolFlag{
		Name:    "server-debug",
		Usage:   "server debug",
		EnvVars: []string{"SERVER_DEBUG"},
		Value:   false,
	},
	&cli.BoolFlag{
		Name:    "server-profiling",
		Usage:   "server profiling",
		EnvVars: []string{"SERVER_PROFILING"},
		Value:   false,
	},
	&cli.StringFlag{
		Name:    "server-metrics-port",
		Usage:   "server metrics port",
		EnvVars: []string{"SERVER_METRICS_PORT"},
		Value:   "4000",
	},
}
