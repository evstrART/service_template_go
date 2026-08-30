package server

import "github.com/urfave/cli/v2"

var rabbitmqFlags = []cli.Flag{
	&cli.StringFlag{
		Name:    "mq-host",
		Usage:   "mq host",
		EnvVars: []string{"MQ_HOST"},
		Value:   "amqp://user:password@localhost:5672/",
	},
}
