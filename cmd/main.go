package main

import (
	"context"
	"os"
	"runtime/debug"

	"github.com/evstrART/go_kit/logger"

	cli "github.com/urfave/cli/v2"

	"service_tpl_go/cmd/migrate"
	"service_tpl_go/cmd/server"
	"service_tpl_go/version"
)

var globalFlags = []cli.Flag{
	&cli.BoolFlag{
		Name:    "debug",
		Usage:   "Debug",
		EnvVars: []string{"DEBUG"},
		Value:   true,
	},
	&cli.BoolFlag{
		Name:    "disable-stack-trace",
		Usage:   "Disable stack trace",
		EnvVars: []string{"DISABLE_STACK_TRACE"},
		Value:   true,
	},
}

// TODO: actualize it

// @Version 1.0.0
// @Title Service template backend API
// @Description API usually works as expected. But sometimes its not true.
// @ContactName Kvadra OS Team
// @Server https://kc-dev.dev.yadro.com https k8s server
// @Server http://kc-dev.dev.yadro.com http k8s server
// @Security AuthorizationHeader Bearer token // TODO: if you need it
func main() {
	defer func() {
		if r := recover(); r != nil {
			logger.Fatalf(context.Background(), "FILTER PANIC: %v, %s", r, debug.Stack())
		}
	}()

	app := &cli.App{
		Usage: "KVADRACLOUD service_tpl_go",
		Commands: []*cli.Command{
			&server.Cmd,
			&migrate.Cmd,
		},
		Flags:   globalFlags,
		Version: version.Version + " (" + version.GitCommit + ")",
		OnUsageError: func(c *cli.Context, _ error, _ bool) error {
			return cli.ShowAppHelp(c)
		},
		Before: func(ctx *cli.Context) error {
			serviceName := "service_tpl_go"

			// place to configure some global stuff
			if ctx.Bool("debug") {
				logger.SetDebugLogger(serviceName, ctx.Bool("disable-stack-trace"))
			} else {
				logger.SetProductionLogger(serviceName)
			}

			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		logger.Error(context.Background(), logger.P0, err.Error())
	}
}
