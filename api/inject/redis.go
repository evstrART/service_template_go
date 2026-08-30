package inject

import (
	"github.com/google/wire"
	"github.com/urfave/cli/v2"

	"github.com/evstrART/go_kit/redis"
)

var redisProviderSet = wire.NewSet(provideRedisClient) //nolint // wire usage

//nolint // temporary unused
func provideRedisClient(c *cli.Context) (*redis.Client, error) {
	if c.Bool("use-local-redis") {
		return redis.NewClientWithoutSentinel(redis.SingleInstanceConfig{
			URL: c.String("redis-host"),
		})
	}

	return redis.NewClient(redis.SentinelConfig{
		BaseRedisConfig: redis.BaseRedisConfig{
			DB: c.Int("redis-db"),
		},
		MasterName:    c.String("redis-master-name"),
		SentinelAddrs: c.StringSlice("redis-sentinels-url"),
	})
}
