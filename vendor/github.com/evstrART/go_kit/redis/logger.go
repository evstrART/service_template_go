package redis

import (
	"context"

	"github.com/evstrART/go_kit/logger"
)

type dummyLogger struct{}

func (d dummyLogger) Printf(ctx context.Context, format string, v ...any) {
	logger.Infof(ctx, "from redis: "+format, v...)
}
