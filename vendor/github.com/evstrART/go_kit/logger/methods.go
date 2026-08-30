package logger

import (
	"context"
	"strconv"

	"go.uber.org/zap"
)

func Errorf(
	ctx context.Context,
	maturity maturityLevel,
	msg string,
	args ...any,
) {
	log.prepare(ctx, zap.String("maturity", strconv.Itoa(int(maturity)))).Sugar().Errorf(msg, args...)
	log.otelf(ctx, errorLevel, maturity, msg, args...)
}

func Warnf(ctx context.Context, msg string, args ...any) {
	log.prepare(ctx).Sugar().Warnf(msg, args...)
	log.otelf(ctx, warnLevel, 0, msg, args...)
}

func Infof(ctx context.Context, msg string, args ...any) {
	log.prepare(ctx).Sugar().Infof(msg, args...)
	log.otelf(ctx, infoLevel, 0, msg, args...)
}

func Debugf(ctx context.Context, msg string, args ...any) {
	log.prepare(ctx).Sugar().Debugf(msg, args...)
	log.otelf(ctx, debugLevel, 0, msg, args...)
}

func Fatalf(ctx context.Context, msg string, args ...any) {
	log.prepare(ctx).Sugar().Fatalf(msg, args...)
	log.otelf(ctx, fatalLevel, 0, msg, args...)
}

func Error(
	ctx context.Context,
	maturity maturityLevel,
	msg string,
	args ...any,
) {
	log.prepare(ctx, zap.String("maturity", strconv.Itoa(int(maturity)))).Sugar().Errorw(msg, args...)
	log.otelw(ctx, errorLevel, maturity, msg, args...)
}

func Warn(ctx context.Context, msg string, args ...any) {
	log.prepare(ctx).Sugar().Warnw(msg, args...)
	log.otelw(ctx, warnLevel, 0, msg, args...)
}

func Info(ctx context.Context, msg string, args ...any) {
	log.prepare(ctx).Sugar().Infow(msg, args...)
	log.otelw(ctx, infoLevel, 0, msg, args...)
}

func Debug(ctx context.Context, msg string, args ...any) {
	log.prepare(ctx).Sugar().Debugw(msg, args...)
	log.otelw(ctx, debugLevel, 0, msg, args...)
}

func Fatal(ctx context.Context, msg string, args ...any) {
	log.prepare(ctx).Sugar().Fatalw(msg, args...)
	log.otelw(ctx, fatalLevel, 0, msg, args...)
}
