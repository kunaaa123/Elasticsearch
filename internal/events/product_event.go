package events

type ProductUpdatedEvent struct {
	ProductID int `json:"product_id"`
}

type ProductDeletedEvent struct {
	ProductID int `json:"product_id"`
}
