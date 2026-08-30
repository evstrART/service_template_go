package rest

import (
	"errors"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	HTTPRequestDurationSecondsHist *prometheus.HistogramVec
	HTTPRequestsTotalCounter       *prometheus.CounterVec
	HTTPRequestWithIPCounter       *prometheus.CounterVec
	HTTPRequestWithRealIPCounter   *prometheus.CounterVec
)

// InitMetrics inits Prometeus HTTP metrics.
//
// NOTE: alko and nitki use the same metrics, so metrics will be from both servers
func InitMetrics() {
	HTTPRequestDurationSecondsHist = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name: "http_request_duration_seconds",
			Help: "HTTP request processing duration",
			Buckets: []float64{
				// 5ms 10ms  25ms   50ms  100  250   500  1s
				0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0,
			},
		},
		[]string{"path", "status_code", "method"},
	)
	err := prometheus.DefaultRegisterer.Register(HTTPRequestDurationSecondsHist)
	if err != nil {
		var alreadyRegisteredError prometheus.AlreadyRegisteredError
		if !errors.As(err, &alreadyRegisteredError) {
			panic(err)
		}
	}

	HTTPRequestsTotalCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total count of HTTP requests",
		},
		[]string{"path", "status_code", "method"},
	)
	err = prometheus.DefaultRegisterer.Register(HTTPRequestsTotalCounter)
	if err != nil {
		var alreadyRegisteredError prometheus.AlreadyRegisteredError
		if !errors.As(err, &alreadyRegisteredError) {
			panic(err)
		}
	}

	HTTPRequestWithIPCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_with_ip_total",
			Help: "HTTP request count with ip addresses",
		},
		[]string{"ip", "status_code"},
	)
	err = prometheus.DefaultRegisterer.Register(HTTPRequestWithIPCounter)
	if err != nil {
		var alreadyRegisteredError prometheus.AlreadyRegisteredError
		if !errors.As(err, &alreadyRegisteredError) {
			panic(err)
		}
	}

	HTTPRequestWithRealIPCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_with_real_ip_total",
			Help: "HTTP request count with header X-Real-IP",
		},
		[]string{"ip", "status_code"},
	)
	err = prometheus.DefaultRegisterer.Register(HTTPRequestWithRealIPCounter)
	if err != nil {
		var alreadyRegisteredError prometheus.AlreadyRegisteredError
		if !errors.As(err, &alreadyRegisteredError) {
			panic(err)
		}
	}
}
