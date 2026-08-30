package mw

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/attributeutils"
	"github.com/evstrART/go_kit/rest/contextkeys"
)

const (
	notProvided = "not provided"

	emptyRoute = "/"
)

type LoggerConfig struct {
	LogRequests            bool
	WithRequestBody        bool
	WithRequestBodyLength  bool
	WithRequestHeaders     bool
	WithResponseBody       bool
	WithResponseBodyFor4xx bool
	WithResponseBodyLength bool
	WithResponseHeaders    bool
	WithUserID             bool
	WithDeviceID           bool
	WithSessionID          bool
	WithUserAgent          bool
}

var LoggerProdConfig = LoggerConfig{
	LogRequests:            true,
	WithRequestBody:        false,
	WithRequestBodyLength:  true,
	WithRequestHeaders:     false,
	WithResponseBody:       false,
	WithResponseBodyFor4xx: false,
	WithResponseHeaders:    false,
	WithResponseBodyLength: true,
	WithUserID:             true,
	WithDeviceID:           true,
	WithSessionID:          true,
	WithUserAgent:          true,
}

var LoggerDebugConfig = LoggerConfig{
	LogRequests:            true,
	WithRequestBody:        false,
	WithRequestBodyLength:  true,
	WithRequestHeaders:     false,
	WithResponseBody:       false,
	WithResponseBodyFor4xx: false,
	WithResponseBodyLength: true,
	WithResponseHeaders:    false,
	WithUserID:             true,
	WithDeviceID:           true,
	WithSessionID:          true,
	WithUserAgent:          true,
}

func Logger(cfg LoggerConfig) fiber.Handler { //nolint // no way to reduce complexity
	hiddenRequestHeaders := map[string]struct{}{
		"authorization": {},
		"cookie":        {},
		"set-cookie":    {},
		"x-auth-token":  {},
		"x-csrf-token":  {},
		"x-xsrf-token":  {},
	}
	hiddenResponseHeaders := map[string]struct{}{
		"set-cookie": {},
	}

	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Set variables
		var (
			once       sync.Once
			errHandler fiber.ErrorHandler
		)

		var errPadding = 15

		// Set error handler once
		once.Do(func() {
			// get the longest possible path
			stack := c.App().Stack()
			for m := range stack {
				for r := range stack[m] {
					if len(stack[m][r].Path) > errPadding {
						errPadding = len(stack[m][r].Path)
					}
				}
			}
			// override error handler
			errHandler = c.App().Config().ErrorHandler
		})

		if cfg.WithRequestBody {
			body := make([]byte, len(c.Request().Body()))

			copy(body, c.Request().Body())

			logger.Debug(c.UserContext(), "request body", "body", string(body))
		}

		// Handle request, store err for logging
		chainErr := c.Next()

		// Manually call error handler
		if chainErr != nil {
			if err := errHandler(c, chainErr); err != nil {
				_ = c.SendStatus(fiber.StatusInternalServerError) //nolint // copy-paste from fiber
			}
		}

		// Set latency stop time
		requestDuration := time.Since(start)

		latency := strings.Clone(requestDuration.String())
		userAgent := strings.Clone(c.Get(fiber.HeaderUserAgent))
		ip := strings.Clone(c.IP())
		method := strings.Clone(c.Method())
		host := strings.Clone(c.Hostname())
		path := strings.Clone(c.Path())
		queries := c.Queries()
		params := c.AllParams()
		route := strings.Clone(c.Route().Path)
		if route == emptyRoute {
			route = strings.Clone(c.OriginalURL())
		}
		status := c.Response().StatusCode()

		var baseAttributes []any
		requestAttributes := defaultRequestAttributes(start, method, host,
			path, queries, params,
			route, ip,
		)
		responseAttributes := defaultResponseAttributes(requestDuration, latency, status)

		if cfg.WithRequestBodyLength {
			requestAttributes["length"] = len(c.Request().Body())
		}

		if cfg.WithRequestHeaders {
			kv := make(map[string]any)

			headers := c.GetReqHeaders()
			for k, v := range headers {
				if _, ok := hiddenRequestHeaders[k]; ok {
					continue
				}

				kv[k] = v
			}

			requestAttributes["header"] = kv
		}

		if cfg.WithResponseBodyLength {
			responseAttributes["length"] = len(c.Response().Body())
		}

		if cfg.WithResponseHeaders {
			kv := make(map[string]any)

			headers := c.GetRespHeaders()
			for k, v := range headers {
				if _, ok := hiddenResponseHeaders[k]; ok {
					continue
				}

				kv[k] = v
			}

			responseAttributes["header"] = kv
		}

		if cfg.WithUserID {
			userID, ok := c.Locals(contextkeys.UserIDCtx).(string)
			if !ok {
				userID = notProvided
			}

			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.UserUUIDLabel, userID)
		}

		if cfg.WithDeviceID {
			deviceID, ok := c.Locals(contextkeys.DeviceIDCtx).(string)
			if !ok {
				deviceID = notProvided
			}
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.DeviceIDLabel, deviceID)
		}

		if cfg.WithSessionID {
			sessionID, ok := c.Locals(contextkeys.SessionIDCtx).(string)
			if !ok {
				sessionID = notProvided
			}
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.SessionIDLabel, sessionID)
		}

		baseAttributes = append(baseAttributes, "status", status)

		if cfg.WithUserAgent {
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, "user-agent", userAgent)
		}

		var attributes []any
		attributes = append(attributes, baseAttributes...)
		attributes = attributeutils.AddAttributePair(attributes, "request", requestAttributes)
		attributes = attributeutils.AddAttributePair(attributes, "response", responseAttributes)

		if cfg.LogRequests {
			msg := method + " request handled"
			switch {
			case status >= 200 && status < 400:
				logger.Info(c.UserContext(), msg, attributes...)
			case status >= 400 && status < 500:
				logger.Warn(c.UserContext(), msg, attributes...)
			case status >= 500:
				logger.Error(c.UserContext(), logger.P1, msg, attributes...)
			}
		}

		is4xxError := status >= 400 &&
			status < 500
		if cfg.WithResponseBody || (is4xxError && cfg.WithResponseBodyFor4xx) {
			body := make([]byte, len(c.Response().Body()))

			copy(body, c.Response().Body())
			logger.Debug(c.UserContext(), "response body", "body", string(body))
		}

		rest.HTTPRequestsTotalCounter.With(prometheus.Labels{
			"path":        route,
			"status_code": strconv.Itoa(status),
			"method":      method,
		}).Add(1)

		rest.HTTPRequestDurationSecondsHist.With(prometheus.Labels{
			"path":        route,
			"status_code": strconv.Itoa(status),
			"method":      method,
		}).Observe(requestDuration.Seconds())

		rest.HTTPRequestWithIPCounter.With(prometheus.Labels{
			"status_code": strconv.Itoa(status),
			"ip":          ip,
		}).Add(1)

		return nil
	}
}

func defaultRequestAttributes(start, method, host, path, query, params, route, ip any) map[string]any {
	attrs := make(map[string]any)

	attrs["time"] = start
	attrs["method"] = method
	attrs["host"] = host
	attrs["path"] = path
	attrs["query"] = query
	attrs["params"] = params
	attrs["route"] = route
	attrs["ip"] = ip

	return attrs
}

func defaultResponseAttributes(end, latency, status any) map[string]any {
	attrs := make(map[string]any)

	attrs["time"] = end
	attrs["latency"] = latency
	attrs["status"] = status

	return attrs
}
