package logger

import (
	"context"
	"runtime"
	"strconv"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func init() {
	SetDebugLogger("unknown", true)
}

type maturityLevel uint8

const (
	P4 = maturityLevel(iota + 1) // low priority
	P3
	P2
	P1
	P0 // critical priority
)

type (
	ServiceLogger struct {
		*zap.Logger

		serviceName string
	}
)

type requestID string
type traceID string
type packageID string

// RequestIDKey is a request id field in logger
// warn: if req-id is already set in ctx, logger ignores this key
const (
	RequestIDKey = requestID("req-id")
	TraceIDKey   = traceID("trace-id")
	PackageIDKey = packageID("package-id")
)

func (l *ServiceLogger) prepare(
	ctx context.Context,
	additionalFields ...zap.Field,
) *zap.Logger {
	reqID, ok := ctx.Value(RequestIDKey).(string)
	if !ok || reqID == "" {
		reqID = "n/a"
	}

	traceID, ok := ctx.Value(TraceIDKey).(string)
	if !ok || traceID == "" {
		traceID = "n/a"
	}

	appID, ok := ctx.Value(PackageIDKey).(string)
	if !ok || appID == "" {
		appID = "n/a"
	}

	_, caller, line, ok := runtime.Caller(2)
	if !ok {
		caller = "n/a"
		line = 0
	}

	additionalFields = append(additionalFields,
		zap.String("req-id", reqID),
		zap.String("service_name", l.serviceName),
		zap.String("caller", caller+":"+strconv.Itoa(line)),
		zap.String("trace-id", traceID),
		zap.String("app-id", appID),
	)

	return l.With(additionalFields...)
}

var log *ServiceLogger

func SetProductionLogger(serviceName string) {
	log = newProductionLogger(serviceName)
}

func SetDebugLogger(serviceName string, disableStackTrace bool) {
	log = newDebugLogger(serviceName, disableStackTrace)
}

func SetPepeLogger(debugMode, disableStackTrace bool) {
	log = newPepeLogger(debugMode, disableStackTrace)
}

func newProductionLogger(serviceName string) *ServiceLogger {
	cfg := zap.NewProductionConfig()

	cfg.DisableStacktrace = true
	cfg.DisableCaller = true
	cfg.EncoderConfig.EncodeTime = zapcore.RFC3339NanoTimeEncoder

	return &ServiceLogger{zap.Must(cfg.Build()), serviceName}
}

func newDebugLogger(serviceName string, disableStackTrace bool) *ServiceLogger {
	cfg := zap.NewProductionConfig()

	cfg.DisableStacktrace = disableStackTrace
	cfg.DisableCaller = true
	cfg.EncoderConfig.EncodeTime = zapcore.RFC3339NanoTimeEncoder
	cfg.Level.SetLevel(zap.DebugLevel)

	return &ServiceLogger{zap.Must(cfg.Build()), serviceName}
}

func newPepeLogger(debugMode, disableStackTrace bool) *ServiceLogger {
	cfg := zap.NewDevelopmentConfig()

	cfg.DisableStacktrace = disableStackTrace
	cfg.DisableCaller = true
	cfg.EncoderConfig.EncodeTime = zapcore.RFC3339NanoTimeEncoder
	cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	cfg.EncoderConfig.ConsoleSeparator = "\t"
	if debugMode {
		cfg.Level.SetLevel(zap.DebugLevel)
	}

	return &ServiceLogger{zap.Must(cfg.Build()), "cli-tool"}
}
