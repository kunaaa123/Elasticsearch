package events

type BranchUpdatedEvent struct {
	BranchID uint `json:"branch_id"`
}

type BranchDeletedEvent struct {
	BranchID uint `json:"branch_id"`
}
