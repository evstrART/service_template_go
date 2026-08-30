package mw

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/attributeutils"
	"github.com/evstrART/go_kit/rest/contextkeys"
)

//nolint // no way to reduce complexity
func OTelLogger(cfg LoggerConfig) fiber.Handler {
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
				_ = c.SendStatus(fiber.StatusInternalServerError)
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
		status := c.Response().StatusCode()
		url := strings.Clone(c.OriginalURL())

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
				userID = "not provided"
			}

			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.UserUUIDLabel, userID)
		}
		if cfg.WithDeviceID {
			deviceID, ok := c.Locals(contextkeys.DeviceIDCtx).(string)
			if !ok {
				deviceID = "not provided"
			}
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.DeviceIDLabel, deviceID)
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
			if status >= 200 && status < 400 {
				logger.Info(c.UserContext(), msg, attributes...)
			} else if status >= 400 && status < 500 {
				logger.Warn(c.UserContext(), msg, attributes...)
			} else if status >= 500 {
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

		httpAttrs := []attribute.KeyValue{
			attribute.String("path", url),
			attribute.String("status_code", strconv.Itoa(status)),
			attribute.String("method", method),
		}

		rest.HTTPReqTotalCounter.Add(c.Context(), 1,
			metric.WithAttributes(httpAttrs...),
		)

		rest.HTTPReqDurationSecondsHist.Record(c.Context(), requestDuration.Seconds(),
			metric.WithAttributes(httpAttrs...),
		)

		rest.HTTPReqWithIPCounter.Add(c.Context(), 1,
			metric.WithAttributes(
				attribute.String("status_code", strconv.Itoa(status)),
				attribute.String("ip", ip),
			),
		)

		return nil
	}
}
