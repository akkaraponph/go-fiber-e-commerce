package domain

import (
	"time"

	"github.com/google/uuid"
)

type Kind string

const (
	Product  Kind = "product"
	Shipping Kind = "shipping"
)

type Review struct {
	ID           uuid.UUID  `json:"id"`
	ProductID    uuid.UUID  `json:"product_id,omitzero"`
	OrderID      uuid.UUID  `json:"order_id,omitzero"`
	UserID       uuid.UUID  `json:"user_id"`
	Rating       int        `json:"rating"`
	Comment      string     `json:"comment"`
	Status       string     `json:"status"`
	DeliveryTime *time.Time `json:"delivery_time,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}
