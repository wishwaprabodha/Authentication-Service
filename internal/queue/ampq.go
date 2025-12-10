package queue

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/logger"

	amqp "github.com/rabbitmq/amqp091-go"
)

type AMQPClient struct {
	conn        *amqp.Connection
	channel     *amqp.Channel
	url         string
	mutex       sync.Mutex
	isConnected bool
	queueConfig config.RabbitMQConfig
	logger      logger.ILogger
	reconnectCh chan struct{}
	notifyClose <-chan *amqp.Error
	appLogger   logger.ILogger
}

type IQueueConnection interface {
	HandleReconnect()
	Publish(exchange, routingKey string, body []byte) error
	Consume(queue string, handler func(context.Context, amqp.Delivery) error) error
	Ping() error
	CreateExchanges() error
	CreateAndBindQueues() error
}

func NewAmqpService(queueConfig config.RabbitMQConfig, logger logger.ILogger) (IQueueConnection, error) {
	amqpUrl := fmt.Sprintf("amqp://%s:%s@%s:%d/%s", queueConfig.User, queueConfig.Password, queueConfig.Host, queueConfig.Port, queueConfig.VHost)
	client := &AMQPClient{
		url:         amqpUrl,
		reconnectCh: make(chan struct{}),
		queueConfig: queueConfig,
		logger:      logger,
	}

	connErr := client.Connect()
	if connErr != nil {
		return nil, connErr
	}

	// declare exchanges
	exchangeErr := client.CreateExchanges()
	if exchangeErr != nil {
		return nil, exchangeErr
	}

	// declare queues binds to exchange
	queueErr := client.CreateAndBindQueues()
	if queueErr != nil {
		return nil, queueErr
	}

	return client, nil
}

func (c *AMQPClient) Connect() error {
	if c.isConnected {
		return errors.New("AMQP: Already connected")
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	conn, err := amqp.Dial(c.url)
	if err != nil {
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		err := conn.Close()
		if err != nil {
			return err
		}
		return err
	}

	go c.HandleReconnect()

	c.conn = conn
	c.channel = ch
	c.notifyClose = c.conn.NotifyClose(make(chan *amqp.Error))
	c.isConnected = true

	return nil
}

func (c *AMQPClient) HandleReconnect() {
	for {
		select {
		case <-c.notifyClose:
			c.mutex.Lock()
			c.isConnected = false
			c.mutex.Unlock()

			c.logger.Info("AMQP: Connection closed, attempting to reconnect...")

			for {
				time.Sleep(5 * time.Second)
				if err := c.Connect(); err != nil {
					c.logger.Error("AMQP: Reconnection failed", err)
					continue
				}

				if err := c.CreateExchanges(); err != nil {
					c.logger.Error("AMQP: Failed to recreate exchanges", err)
					continue
				}

				if err := c.CreateAndBindQueues(); err != nil {
					c.logger.Error("AMQP: Failed to recreate queues", err)
					continue
				}

				c.logger.Info("AMQP: Successfully reconnected")
				break
			}
		}
	}
}

// Publish sends a message to the specified exchange with routing key
func (c *AMQPClient) Publish(exchange, routingKey string, body []byte) error {
	if !c.isConnected {
		return errors.New("AMQP: Not connected")
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.channel == nil {
		return errors.New("AMQP: Channel is closed")
	}

	return c.channel.PublishWithContext(
		context.Background(),
		exchange,
		routingKey,
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        body,
		},
	)
}

// Consume sets up a consumer on the specified queue
func (c *AMQPClient) Consume(queue string, handler func(context.Context, amqp.Delivery) error) error {
	if !c.isConnected {
		return errors.New("AMQP: Not connected")
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.channel == nil {
		return errors.New("AMQP: Channel is closed")
	}

	msgs, err := c.channel.Consume(
		queue, // queue name
		"",    // consumer tag (empty for auto-generation)
		false, // auto-ack set to false for manual acknowledgment
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to create consumer: %w", err)
	}

	go func() {
		for msg := range msgs {
			func() {
				defer func() {
					if r := recover(); r != nil {
						c.logger.Error("Panic in message handler", r.(error))
					}
				}()
				handlerErr := handler(context.Background(), msg)
				if handlerErr != nil {
					c.logger.Error("Failed to consume message", handlerErr)
					msg.Nack(false, true)
				}
				ackErr := msg.Ack(false) // acknowledge message after processing
				if ackErr != nil {
					c.logger.Error("Failed to acknowledge message", ackErr)
				}
			}()
		}
	}()

	return nil
}

func (c *AMQPClient) Ping() error {
	if !c.isConnected {
		return errors.New("AMQP: Not connected")
	}
	ch, err := c.conn.Channel()
	if err != nil {
		return err
	}
	defer func(ch *amqp.Channel) {
		err := ch.Close()
		if err != nil {

		}
	}(ch)
	return nil
}

func (c *AMQPClient) CreateExchanges() error {
	exchangeList := c.queueConfig.Exchanges
	for _, exchange := range exchangeList {
		err := c.channel.ExchangeDeclare(
			exchange.Name,
			exchange.Type,
			exchange.Durable,
			exchange.AutoDelete,
			exchange.Internal,
			false,
			exchange.Arguments,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *AMQPClient) CreateAndBindQueues() error {
	consumerList := c.queueConfig.Consumers
	for _, consumer := range consumerList {
		queue, err := c.channel.QueueDeclare(
			consumer.Queue,
			consumer.Durable,
			consumer.AutoDelete,
			false,
			false,
			nil,
		)

		if err != nil {
			return err
		}

		bindErr := c.channel.QueueBind(
			queue.Name,
			consumer.RoutingKey,
			consumer.Exchange,
			false,
			nil,
		)

		if bindErr != nil {
			return bindErr
		}

	}
	return nil
}
