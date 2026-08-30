package rest

import (
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

var (
	HTTPReqDurationSecondsHist metric.Float64Histogram
	HTTPReqTotalCounter        metric.Int64Counter
	HTTPReqWithIPCounter       metric.Int64Counter
	HTTPReqWithRealIPCounter   metric.Int64Counter
)

// InitOtelMetrics inits Prometeus HTTP metrics.
//
// NOTE: alko and nitki use the same metrics, so metrics will be from both servers
func InitOtelMetrics() {
	var err error
	meter := otel.Meter("http_metrics")

	// With attributes in use ("path", "status_code", "method")
	HTTPReqDurationSecondsHist, err = meter.Float64Histogram(
		"http_request_duration_seconds",
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(
			// 5ms 10ms  25ms   50ms  100  250   500  1s
			0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0,
		),
	)
	if err != nil {
		panic(fmt.Errorf("error to setup metrics %w", err))
	}

	// With attributes in use ("path", "status_code", "method")
	HTTPReqTotalCounter, err = meter.Int64Counter("http_requests_total")
	if err != nil {
		panic(fmt.Errorf("error to setup metrics %w", err))
	}

	// With attributes in use ("ip", "status_code")
	HTTPReqWithIPCounter, err = meter.Int64Counter("http_requests_with_ip_total")
	if err != nil {
		panic(fmt.Errorf("error to setup metrics %w", err))
	}

	// With attributes in use ("ip", "status_code")
	HTTPReqWithRealIPCounter, err = meter.Int64Counter("http_requests_with_real_ip_total")
	if err != nil {
		panic(fmt.Errorf("error to setup metrics %w", err))
	}
}
