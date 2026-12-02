package domain

import (
	"time"

	"github.com/google/uuid"
)

type Coupon struct {
	ID            uuid.UUID `json:"id"`
	Code          string    `json:"code"`
	Description   string    `json:"description"`
	DiscountType  string    `json:"discount_type"`
	DiscountValue int64     `json:"discount_value"`
	StartDate     time.Time `json:"start_date"`
	EndDate       time.Time `json:"end_date"`
	CreatedBy     uuid.UUID `json:"created_by"`
}

// DiscountValue represents minor units for a fixed discount or a whole percent.
func (c Coupon) Discount(subtotal int64) int64 {
	if c.DiscountType == "fixed" {
		return min(subtotal, c.DiscountValue)
	}
	return subtotal/100*c.DiscountValue + subtotal%100*c.DiscountValue/100
}
