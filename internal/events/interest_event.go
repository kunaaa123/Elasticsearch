package events

type InterestUpdatedEvent struct {
	InterestID int `json:"interest_id"`
}

type InterestDeletedEvent struct {
	InterestID int `json:"interest_id"`
}
