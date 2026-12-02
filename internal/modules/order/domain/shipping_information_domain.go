package domain

import (
	"time"

	"github.com/google/uuid"
)

type ShippingInfo struct {
	ID                    uuid.UUID  `json:"id"`
	OrderID               uuid.UUID  `json:"order_id"`
	Address               string     `json:"address"`
	Method                string     `json:"method"`
	ShippingCostMinor     int64      `json:"shipping_cost_minor"`
	TrackingNumber        string     `json:"tracking_number"`
	ShippedAt             *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt           *time.Time `json:"delivered_at,omitempty"`
	EstimatedDeliveryDate *time.Time `json:"estimated_delivery_date,omitempty"`
}
