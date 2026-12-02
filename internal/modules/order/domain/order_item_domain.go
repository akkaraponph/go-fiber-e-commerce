package domain

import (
	"time"

	"github.com/google/uuid"
)

type OrderItem struct {
	ID         uuid.UUID `json:"id"`
	OrderID    uuid.UUID `json:"order_id"`    // References the Order table to link the item to a specific order
	ProductID  uuid.UUID `json:"product_id"`  // References the Product table to identify the product being ordered
	Quantity   int       `json:"quantity"`    // Quantity of the product ordered
	UnitPrice  float64   `json:"unit_price"`  // Price per unit of the product at the time of purchase
	TotalPrice float64   `json:"total_price"` // Total price for this item, calculated as qty * unit_price
	CreatedAt  time.Time `json:"created_at"`  // Timestamp when the order item record was created
	UpdatedAt  time.Time `json:"updated_at"`  // Timestamp when the order item record was last updated
}
