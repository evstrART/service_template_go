package server

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"
	"slices"
	"syscall"

	"github.com/urfave/cli/v2"

	"github.com/evstrART/go_kit/logger"

	"service_tpl_go/api/inject"
)

var Cmd = cli.Command{
	Name:  "server",
	Usage: "Command description",
	Flags: slices.Concat(cmdFlags, authFlags, postgresFlags, rabbitmqFlags, redisFlags),
	OnUsageError: func(c *cli.Context, _ error, _ bool) error {
		return cli.ShowCommandHelp(c, "run")
	},
	Action: run,
}

func run(c *cli.Context) error {
	defer func() {
		if r := recover(); r != nil {
			logger.Fatalf(c.Context, "panic: %v stack: %s", r, debug.Stack())
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	signal.Notify(sig, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		select {
		case <-ctx.Done():
			return
		case s := <-sig:
			logger.Infof(ctx, "signal %s received", s.String())
			cancel()
		}
	}()

	app, err := inject.InitializeApplication(c, ctx)
	if err != nil {
		logger.Fatalf(ctx, "main: cannot initialize server: %s", err)
	}

	// defer func() {
	// 	err = app.GRPCConnection.Close()
	// 	if err != nil {
	// 		logger.Error(ctx, logger.P0, "error on closing grpc connection: "+err.Error())
	// 	}

	// 	err = app.PostgresClient.Close()
	// 	if err != nil {
	// 		logger.Error(ctx, logger.P0, "error on closing postgres connection: "+err.Error())
	// 	}

	// 	err = app.RedisClient.Close()
	// 	if err != nil {
	// 		logger.Error(ctx, logger.P0, "error on closing redis connection: "+err.Error())
	// 	}

	// 	app.MQClient.Close()
	// }()

	go app.RestServer.Run(ctx)

	<-ctx.Done()

	err = app.RestServer.Shutdown(ctx)
	if err != nil {
		logger.Error(ctx, logger.P0, "error on shutdown rest service: "+err.Error())
	}
	logger.Debug(ctx, "ctx end received")

	return nil
}
