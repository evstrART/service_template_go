package redis

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"

	"github.com/evstrART/go_kit/logger"
)

const (
	DefaultContextTimeoutEnabled = true
	DefaultMaxActiveConns        = 15
)

type (
	Client struct {
		*redis.Client
	}

	BaseRedisConfig struct {
		DB int

		ContextTimeoutEnabled bool
		// If you set MaxActiveConns, make sure MaxActiveConns >= PoolSize to avoid:
		// 		1) Wasted semaphore acquisitions (when MaxActiveConns < PoolSize)
		// 		2) Artificial concurrency limits (when MaxActiveConns > PoolSize)
		// https://github.com/redis/go-redis/issues/3587#issuecomment-3602521770
		MaxActiveConns int
		PoolSize       int
	}

	SentinelConfig struct {
		BaseRedisConfig

		MasterName    string
		SentinelAddrs []string
	}

	SingleInstanceConfig struct {
		BaseRedisConfig

		URL string
	}
)

func NewClient(sentinelConfig SentinelConfig) (client *Client, err error) {
	if sentinelConfig.MaxActiveConns == 0 {
		sentinelConfig.MaxActiveConns = DefaultMaxActiveConns
	}

	if sentinelConfig.PoolSize == 0 {
		sentinelConfig.PoolSize = sentinelConfig.MaxActiveConns
	}

	redisConfig := &redis.FailoverOptions{
		MasterName:            sentinelConfig.MasterName,
		SentinelAddrs:         sentinelConfig.SentinelAddrs,
		DB:                    sentinelConfig.DB,
		ContextTimeoutEnabled: sentinelConfig.ContextTimeoutEnabled,
		MaxActiveConns:        sentinelConfig.MaxActiveConns,
		PoolSize:              sentinelConfig.PoolSize,
	}
	redisClient := redis.NewFailoverClient(redisConfig)

	redis.SetLogger(dummyLogger{})

	if err := redisotel.InstrumentTracing(redisClient); err != nil {
		return nil, fmt.Errorf("failed to enable tracing for Redis: %w", err)
	}

	if err := redisotel.InstrumentMetrics(redisClient); err != nil {
		return nil, fmt.Errorf("failed to enable metrics for Redis: %w", err)
	}

	client = &Client{redisClient}

	if client.Ping(context.Background()) != nil {
		return nil, fmt.Errorf("failed to connect to the Redis: %v", sentinelConfig.SentinelAddrs)
	}
	logger.Infof(context.Background(), "Redis client successfully connect to %v", sentinelConfig.SentinelAddrs)

	return client, nil
}

func NewClientWithoutSentinel(clientConfig SingleInstanceConfig) (client *Client, err error) {
	redisConfig, err := redis.ParseURL(clientConfig.URL)
	if err != nil {
		err = fmt.Errorf("failed to parse URL for Redis: %w", err)

		return
	}

	if clientConfig.MaxActiveConns == 0 {
		clientConfig.MaxActiveConns = DefaultMaxActiveConns
	}

	if clientConfig.PoolSize == 0 {
		clientConfig.PoolSize = clientConfig.MaxActiveConns
	}

	redisConfig.DB = clientConfig.DB

	redisClient := redis.NewClient(redisConfig)

	redis.SetLogger(dummyLogger{})

	client = &Client{redisClient}

	if client.Ping(context.Background()) != nil {
		return nil, errors.New("failed to connect to the Redis: " + redisConfig.Addr)
	}
	logger.Infof(context.Background(), "Redis successfully connect to %v", redisConfig.Addr)

	return client, nil
}

func (c *Client) Ping(ctx context.Context) error {
	return c.Client.Ping(ctx).Err()
}

func (c *Client) Close() error {
	return c.Client.Close()
}
