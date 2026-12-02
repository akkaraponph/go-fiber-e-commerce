package domain

import (
	"time"

	"github.com/google/uuid"
)

type Payment struct {
	ID            uuid.UUID `json:"id"`
	OrderID       uuid.UUID `json:"order_id"`
	PaymentDate   time.Time `json:"payment_date"`
	PaymentMethod string    `json:"payment_method"`
	AmountMinor   int64     `json:"amount_minor"`
	Status        string    `json:"status"`
	TransactionID string    `json:"transaction_id"`
}

type Details struct {
	Billing  *BillingInfo  `json:"billing"`
	Shipping *ShippingInfo `json:"shipping"`
	Payment  *Payment      `json:"payment"`
}
