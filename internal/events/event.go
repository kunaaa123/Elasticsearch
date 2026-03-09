package events

// EventProducer = interface ที่ Producer ต้อง implement
type EventProducer interface {
	PublishBranchUpdated(evt BranchUpdatedEvent) error
	PublishBranchDeleted(evt BranchDeletedEvent) error
	PublishProductUpdated(evt ProductUpdatedEvent) error
	PublishProductDeleted(evt ProductDeletedEvent) error
	PublishInterestUpdated(evt InterestUpdatedEvent) error
	PublishInterestDeleted(evt InterestDeletedEvent) error
	PublishProductOptionUpdated(evt ProductOptionUpdatedEvent) error
	PublishProductOptionDeleted(evt ProductOptionDeletedEvent) error
}
