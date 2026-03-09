package events

import (
	"context"
	"time"

	"ESSTS/internal/mq"
)

type rabbitProducerWrapper struct {
	prod       mq.Producer
	routingKey string
}

func NewEventProducerWithMQ(prod mq.Producer, routingKey string) EventProducer {
	return &rabbitProducerWrapper{prod: prod, routingKey: routingKey}
}

func (p *rabbitProducerWrapper) publish(typeName string, data interface{}) error {
	body, err := mq.MarshalEnvelope(typeName, data)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return p.prod.Publish(ctx, p.routingKey, body)
}

func (p *rabbitProducerWrapper) PublishBranchUpdated(evt BranchUpdatedEvent) error {
	return p.publish("branch.updated", evt)
}
func (p *rabbitProducerWrapper) PublishBranchDeleted(evt BranchDeletedEvent) error {
	return p.publish("branch.deleted", evt)
}
func (p *rabbitProducerWrapper) PublishProductUpdated(evt ProductUpdatedEvent) error {
	return p.publish("product.updated", evt)
}
func (p *rabbitProducerWrapper) PublishProductDeleted(evt ProductDeletedEvent) error {
	return p.publish("product.deleted", evt)
}
func (p *rabbitProducerWrapper) PublishInterestUpdated(evt InterestUpdatedEvent) error {
	return p.publish("interest.updated", evt)
}
func (p *rabbitProducerWrapper) PublishInterestDeleted(evt InterestDeletedEvent) error {
	return p.publish("interest.deleted", evt)
}
func (p *rabbitProducerWrapper) PublishProductOptionUpdated(evt ProductOptionUpdatedEvent) error {
	return p.publish("product_option.updated", evt)
}
func (p *rabbitProducerWrapper) PublishProductOptionDeleted(evt ProductOptionDeletedEvent) error {
	return p.publish("product_option.deleted", evt)
}
