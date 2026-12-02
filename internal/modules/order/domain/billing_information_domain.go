package domain

import (
	"time"

	"github.com/google/uuid"
)

// BillingInfo contains billing details associated with user orders.
type BillingInfo struct {
	ID        uuid.UUID `json:"id"`         // Unique identifier for each billing information record
	UserID    uuid.UUID `json:"user_id"`    // References the User table to link the billing info to a specific user
	OrderID   uuid.UUID `json:"order_id"`   // References the Order table to link the billing info to a specific order
	Address   string    `json:"address"`    // Billing address for the order
	Phone     string    `json:"phone"`      // Phone number associated with the billing information
	Email     string    `json:"email"`      // Email address associated with the billing information
	Method    string    `json:"method"`     // Method used for billing (e.g., 'Credit Card', 'Bank Transfer')
	CreatedAt time.Time `json:"created_at"` // Timestamp when the billing information record was created
	UpdatedAt time.Time `json:"updated_at"` // Timestamp when the billing information record was last updated
}
