package queue

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type IEventHandler interface {
	HandleEvent(ctx context.Context, msg amqp.Delivery) error
}
