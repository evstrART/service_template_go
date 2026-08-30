package inject

import "github.com/google/wire"

// servicesSet aggregates the wire sets of every optional infrastructure client.
// Each provider lives in its own file (postgres.go, redis.go, mq.go, grpc.go) so
// that scripts/bootstrap.sh can drop a component by removing the file and its
// line below.
var servicesSet = wire.NewSet( //nolint // wire usage
	postgresProviderSet,
	grpcProviderSet,
	redisProviderSet,
	mqProviderSet,
)
