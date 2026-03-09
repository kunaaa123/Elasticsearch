package events

type ProductOptionUpdatedEvent struct {
	ProductOptionID int `json:"product_option_id"`
	ProductID       int `json:"product_id"` // optional (เผื่ออยากใช้ตรงๆ)
}

type ProductOptionDeletedEvent struct {
	ProductOptionID int `json:"product_option_id"`
	ProductID       int `json:"product_id"` // ใช้ตอน worker reindex หลังลบ
}
