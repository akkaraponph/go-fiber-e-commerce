package domain

import (
	"time"

	"github.com/google/uuid"
)

// ShippingInfo contains shipping details for orders.
type ShippingInfo struct {
	ID                    uuid.UUID `json:"id"`                      // Unique identifier for each shipping record
	OrderID               uuid.UUID `json:"order_id"`                // References the Order table to link the shipping info to a specific order
	Address               string    `json:"address"`                 // Address where the order will be shipped
	Method                string    `json:"method"`                  // Method of shipping (e.g., 'Standard', 'Express')
	ShippingCost          float64   `json:"shipping_cost"`           // Cost of shipping the order
	TrackingNumber        string    `json:"tracking_number"`         // Tracking number for the shipment
	ShippedAt             time.Time `json:"shipped_at"`              // Timestamp when the order was shipped
	DeliveredAt           time.Time `json:"delivered_at"`            // Timestamp when the order was delivered
	EstimatedDeliveryDate time.Time `json:"estimated_delivery_date"` // Estimated delivery date for the order
	CreatedAt             time.Time `json:"created_at"`              // Timestamp when the shipping information record was created
	UpdatedAt             time.Time `json:"updated_at"`              // Timestamp when the shipping information record was last updated
}
