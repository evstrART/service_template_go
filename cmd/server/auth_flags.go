package server

import "github.com/urfave/cli/v2"

var authFlags = []cli.Flag{
	&cli.StringFlag{
		Name:    "auth-host",
		Usage:   "auth host",
		EnvVars: []string{"AUTH_HOST"},
		Value:   "kc-dev.dev.yadro.com:443",
	},
}
