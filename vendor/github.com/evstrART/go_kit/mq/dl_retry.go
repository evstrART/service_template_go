package mq

import (
	"fmt"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

const (
	deadMsgDelaySuffix = "-dl-delay"

	DefaultDeadLetterRetryDelay = time.Second * 30
)

// DeclareQueueWithDelayDeadLetterRetry queue with delayed retray dead message
func (ch *Channel) DeclareQueueWithDelayDeadLetterRetry(
	delay time.Duration,
	name string,
	durable bool,
	autoDelete bool,
	exclusive bool,
	noWait bool,
	args amqp091.Table,
) (queue amqp091.Queue, err error) {
	delayQueueName := name + deadMsgDelaySuffix

	if args == nil {
		args = amqp091.Table{}
	}
	args["x-dead-letter-exchange"] = ""
	args["x-dead-letter-routing-key"] = delayQueueName
	queue, err = ch.QueueDeclare(
		name,       // name
		durable,    // durable
		autoDelete, // delete when unused
		exclusive,  // exclusive
		noWait,     // no-wait
		args,       // args
	)
	if err != nil {
		return amqp091.Queue{}, fmt.Errorf("DeclareDelayDeadMsgExchangeForQueue: Failed to declare queue %w", err)
	}

	_, err = ch.QueueDeclare(
		delayQueueName, // name
		true,           // durable
		false,          // delete when unused
		false,          // exclusive
		false,          // no-wait
		amqp091.Table{
			"x-dead-letter-exchange":    "",
			"x-dead-letter-routing-key": name,
			"x-message-ttl":             delay.Milliseconds(),
		}, // args
	)
	if err != nil {
		return amqp091.Queue{}, fmt.Errorf("DeclareDelayDeadMsgExchangeForQueue: Failed to declare delay queue %w", err)
	}

	return queue, nil
}
