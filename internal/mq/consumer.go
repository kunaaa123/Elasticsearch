package mq

import (
	"context"
	"encoding/json"

	"github.com/rabbitmq/amqp091-go"
)

type Consumer interface {
	Consume(ctx context.Context, queue string, handler func(EventEnvelope) error) error
	Close() error
}

type rabbitConsumer struct {
	conn *amqp091.Connection
	ch   *amqp091.Channel
}

type ConsumerConfig struct {
	URL          string
	Queue        string
	Exchange     string
	ExchangeType string
	Routing      string
}

func NewConsumer(cfg ConsumerConfig) (Consumer, error) {
	conn, err := amqp091.Dial(cfg.URL)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	// Exchange
	if err := ch.ExchangeDeclare(
		cfg.Exchange,
		cfg.ExchangeType,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	// Queue
	if _, err := ch.QueueDeclare(
		cfg.Queue,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,
	); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	// Bind
	if err := ch.QueueBind(
		cfg.Queue,
		cfg.Routing,
		cfg.Exchange,
		false,
		nil,
	); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	return &rabbitConsumer{conn: conn, ch: ch}, nil
}

func (c *rabbitConsumer) Consume(ctx context.Context, queue string, handler func(EventEnvelope) error) error {
	msgs, err := c.ch.Consume(queue, "", true, false, false, false, nil)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case m, ok := <-msgs:
			if !ok {
				return nil
			}
			var env EventEnvelope
			if err := json.Unmarshal(m.Body, &env); err != nil {
				// skip malformed
				continue
			}
			_ = handler(env)
		}
	}
}

func (c *rabbitConsumer) Close() error {
	if c.ch != nil {
		_ = c.ch.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
