package mq

import (
	"context"
	"maps"
	"net/url"
	"time"

	"github.com/pkg/errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/evstrART/go_kit/logger"
)

type (
	Client struct {
		uri        *url.URL
		config     Config
		connection Connection
		Channel    Channel

		blocking chan amqp.Blocking
		closing  chan *amqp.Error
	}

	Connection struct {
		*amqp.Connection
	}

	Channel struct {
		*amqp.Channel
	}
	Config struct {
		MessagePrefetchCount int
		Confirm              bool
	}
)

var (
	ErrConnectionLost    = errors.New("connection with Rabbit MQ was lost")
	ErrChannelWasBlocked = errors.New("channel was blocked")
)

func NewClient(uri string) *Client {
	uriValue, err := url.ParseRequestURI(uri)
	if err != nil {
		logger.Fatal(context.Background(), "error with parsing Rabbit MQ url: "+err.Error(), "url", uri)
	}

	return &Client{
		uri: uriValue,
		config: Config{
			MessagePrefetchCount: 1,
		},
	}
}

func NewClientWithConfig(uri string, cfg Config) *Client {
	uriValue, err := url.ParseRequestURI(uri)
	if err != nil {
		logger.Fatal(context.Background(), "error with parsing Rabbit MQ url: "+err.Error(), "url", uri)
	}

	return &Client{
		uri:    uriValue,
		config: cfg,
	}
}

// Deprecated: use NewClientWithConfig instead.
// Use before connect if you want to override default config.
func (c *Client) SetConfig(config Config) {
	c.config = config
}

func (c *Client) Connect(ctx context.Context) error {
	if err := c.setConnection(ctx); err != nil {
		return err
	}

	go func(ctx context.Context) {
		defer c.Close()

		for {
			select {
			case <-ctx.Done():
				logger.Infof(ctx, "context was done")

				return
			case block, ok := <-c.blocking:
				if !ok {
					logger.Infof(ctx, "MQ blocking channel was closed")

					return
				}
				waitingTimeMillis := 200
				logger.Infof(ctx, "MQ channel was blocked (%s). Waiting for %d ms", block.Reason, waitingTimeMillis)
				time.Sleep(time.Duration(waitingTimeMillis) * time.Millisecond)

				if block.Active {
					logger.Fatalf(ctx, "MQ channel still was blocked")
				}

				logger.Infof(ctx, "MQ channel was unblocked")
			case err, ok := <-c.closing:
				if !ok {
					logger.Fatalf(ctx, "MQ closing channel was closed")
				}
				logger.Fatalf(ctx, "MQ channel was closed (%d): %s", err.Code, err.Reason)
			}
		}
	}(ctx)

	logger.Infof(context.Background(), "Rabbit MQ client successfully connect to %v:%v", c.uri.Host, c.uri.Port())

	return nil
}

// Close function. Need to close context before invocation!!!
func (c *Client) Close() {
	if c.connection.Connection == nil {
		return
	}

	if !c.connection.IsClosed() {
		c.connection.Close() //nolint // force closing
	}

	if !c.Channel.IsClosed() {
		c.Channel.Close() //nolint // force closing
	}
}

func (c *Client) PublishWithContext(
	ctx context.Context,
	exchange, key string,
	mandatory, immediate bool,
	msg amqp.Publishing,
) error {
	ctx, span := otel.Tracer("").Start(ctx, "amqp.Publish",
		trace.WithAttributes(
			attribute.String("mq.exchange", exchange),
			attribute.String("mq.route", key),
			attribute.String("mq.msg.type", msg.Type)))
	defer span.End()

	if msg.Headers != nil {
		maps.Insert(msg.Headers, maps.All(InjectAMQPHeaders(ctx)))
	} else {
		msg.Headers = InjectAMQPHeaders(ctx)
	}

	return c.Channel.Publish(exchange, key, mandatory, immediate, msg)
}

func (c *Client) PublishWithDeferredConfirm(
	ctx context.Context,
	exchange, key string,
	mandatory, immediate bool,
	msg amqp.Publishing,
) (*amqp.DeferredConfirmation, error) {
	ctx, span := otel.Tracer("").Start(ctx, "amqp.PublishWithDeferredConfirm",
		trace.WithAttributes(
			attribute.String("mq.exchange", exchange),
			attribute.String("mq.route", key),
			attribute.String("mq.msg.type", msg.Type)))
	defer span.End()

	if msg.Headers != nil {
		maps.Insert(msg.Headers, maps.All(InjectAMQPHeaders(ctx)))
	} else {
		msg.Headers = InjectAMQPHeaders(ctx)
	}

	return c.Channel.PublishWithDeferredConfirm(exchange, key, mandatory, immediate, msg)
}

func (c *Client) setConnection(ctx context.Context) error {
	connection, err := amqp.Dial(c.uri.String())
	if err != nil {
		return errors.New("[mq client] connection creating is failed: " + err.Error())
	}

	c.connection = Connection{connection}

	channel, err := c.connection.Channel()
	if err != nil {
		return errors.New("[mq client] channel creating is failed: " + err.Error())
	}

	err = channel.Qos(c.config.MessagePrefetchCount, 0, false)
	if err != nil {
		logger.Fatalf(ctx, "[mq client] error with setting qos: %s", err.Error())
	}

	if c.config.Confirm {
		err = channel.Confirm(false)
		if err != nil {
			logger.Fatalf(ctx, "[mq client] error with set confirm mode: %s", err.Error())
		}
	}

	c.Channel = Channel{channel}

	c.blocking = make(chan amqp.Blocking)
	c.blocking = c.connection.NotifyBlocked(c.blocking)

	c.closing = make(chan *amqp.Error)
	c.closing = c.connection.NotifyClose(c.closing)

	return nil
}

func AckMessage(ctx context.Context, msg amqp.Delivery, ack bool) {
	if ack {
		if err := msg.Ack(false); err != nil {
			logger.Error(ctx, logger.P0, "error with message ack", logger.ErrorLabel, err)
		}
		logger.Info(ctx, "message successfully acked", "type", msg.Type)
	} else {
		if err := msg.Nack(false, false); err != nil {
			logger.Error(ctx, logger.P0, "error with message nack", logger.ErrorLabel, err)
		}
		logger.Info(ctx, "message successfully nacked", "type", msg.Type)
	}
}
