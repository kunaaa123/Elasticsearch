package mq

import (
	"context"
	"encoding/json"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type Producer interface {
	Publish(ctx context.Context, routingKey string, body []byte) error
	Close() error
}

type rabbitProducer struct {
	conn     *amqp091.Connection
	ch       *amqp091.Channel
	exchange string
}

type ProducerConfig struct {
	URL          string
	Exchange     string
	ExchangeType string
}

func NewProducer(cfg ProducerConfig) (Producer, error) {
	conn, err := amqp091.Dial(cfg.URL)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}
	// Declare exchange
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
	return &rabbitProducer{conn: conn, ch: ch, exchange: cfg.Exchange}, nil
}

func (p *rabbitProducer) Publish(ctx context.Context, routingKey string, body []byte) error {
	return p.ch.PublishWithContext(ctx,
		p.exchange,
		routingKey,
		false,
		false,
		amqp091.Publishing{
			ContentType:  "application/json",
			Timestamp:    time.Now(),
			Body:         body,
			DeliveryMode: amqp091.Persistent, // ทำให้ message อยู่รอด
		},
	)
}

func (p *rabbitProducer) Close() error {
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// Envelope message (type + data)
type EventEnvelope struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

func MarshalEnvelope(t string, data interface{}) ([]byte, error) {
	return json.Marshal(EventEnvelope{Type: t, Data: data})
}
