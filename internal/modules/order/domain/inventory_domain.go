package domain

import (
	"time"

	"github.com/google/uuid"
)

type Inventory struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"` // References the Product table to link the inventory record to a specific product
	Quantity  int       `json:"quantity"`   // Quantity of the product available in inventory
	CreatedAt time.Time `json:"created_at"` // Timestamp when the inventory item record was created
	UpdatedAt time.Time `json:"updated_at"` // Timestamp when the inventory record was last updated
}
