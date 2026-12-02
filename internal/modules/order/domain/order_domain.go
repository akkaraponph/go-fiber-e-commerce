package domain

import (
	"time"

	"github.com/google/uuid"
)

// Order is the order aggregate. It carries no persistence concerns; the GORM
// mapping lives in adapters/persistence.
type Order struct {
	ID           uuid.UUID  `json:"id"`
	TotalPrice   float64    `json:"total_price"`
	Status       string     `json:"status"`
	OrderDate    time.Time  `json:"order_date"`
	DeliveryDate *time.Time `json:"delivery_date"`
	CreatedBy    uuid.UUID  `json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
