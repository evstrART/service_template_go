package inject

import (
	"context"
	"errors"

	"github.com/google/wire"
	"github.com/urfave/cli/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/evstrART/go_kit/mq"
	"github.com/evstrART/go_kit/postgres"
	"github.com/evstrART/go_kit/redis"
)

// wire set for all microservices
var servicesSet = wire.NewSet( //nolint // wire usage
	providePostgresClient,
	provideAuthConnection,
	provideRedisClient,
	provideRabbitMqClient,
)

//nolint // temporary unused
func providePostgresClient(c *cli.Context) (*postgres.Client, error) {
	return postgres.NewClient(postgres.Config{
		User:       c.String("postgres-user"),
		Password:   c.String("postgres-password"),
		Host:       c.String("postgres-host"),
		DBName:     c.String("postgres-db-name"),
		DisableTLS: c.Bool("postgres-disable-tls"),
	})
}

//nolint // temporary unused
func provideAuthConnection(c *cli.Context) (*grpc.ClientConn, error) {
	return grpc.NewClient(c.String("auth-host"), grpc.WithTransportCredentials(insecure.NewCredentials()))
}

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

//nolint // temporary unused
func provideRabbitMqClient(ctx context.Context, c *cli.Context) (*mq.Client, error) {
	mqClient := mq.NewClient(c.String("mq-host"))
	if err := mqClient.Connect(ctx); err != nil {
		return nil, errors.New("error with connecting to mqClient: " + err.Error())
	}

	return mqClient, nil
}
