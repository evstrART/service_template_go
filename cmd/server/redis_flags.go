package server

import "github.com/urfave/cli/v2"

var redisFlags = []cli.Flag{
	&cli.BoolFlag{
		Name:    "use-local-redis",
		Usage:   "use local redis",
		EnvVars: []string{"USE_LOCAL_REDIS"},
		Value:   true,
	},
	&cli.StringFlag{
		Name:    "redis-host",
		Usage:   "redis host",
		EnvVars: []string{"REDIS_HOST"},
		Value:   "localhost:6379",
	},
	&cli.StringFlag{
		Name:    "redis-master-name",
		Usage:   "redis master name",
		EnvVars: []string{"REDIS_MASTER_NAME"},
		Value:   "mymaster",
	},
	&cli.IntFlag{
		Name:    "redis-db",
		Usage:   "redis db",
		EnvVars: []string{"REDIS_DB"},
		Value:   0,
	},
	&cli.StringSliceFlag{
		Name:    "redis-sentinels-url",
		Usage:   "redis sentinels url",
		EnvVars: []string{"REDIS_SENTINELS_URL"},
		Value:   cli.NewStringSlice("localhost:5672", "localhost:5673"),
	},
}
