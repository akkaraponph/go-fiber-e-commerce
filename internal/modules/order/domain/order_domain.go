package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Status is an order's lifecycle state.
type Status string

const (
	StatusPending   Status = "pending"
	StatusPaid      Status = "paid"
	StatusShipped   Status = "shipped"
	StatusDelivered Status = "delivered"
	StatusCancelled Status = "cancelled"
)

var (
	ErrInvalidTransition = errors.New("invalid order status transition")
	ErrInvalidLine       = errors.New("invalid order line")
)

// transitions lists the allowed next states for each state.
var transitions = map[Status][]Status{
	StatusPending: {StatusPaid, StatusCancelled},
	StatusPaid:    {StatusShipped},
	StatusShipped: {StatusDelivered},
}

// CanTransition reports whether the order may move to next.
func (s Status) CanTransition(next Status) bool {
	for _, n := range transitions[s] {
		if n == next {
			return true
		}
	}
	return false
}

// Order is the order aggregate. Money is in minor currency units. It carries no
// persistence concerns; the GORM mapping lives in adapters/persistence.
type Order struct {
	ID            uuid.UUID   `json:"id"`
	TotalAmount   int64       `json:"total_amount"`
	SubtotalMinor int64       `json:"subtotal_minor"`
	DiscountMinor int64       `json:"discount_minor"`
	ShippingMinor int64       `json:"shipping_minor"`
	StockReserved bool        `json:"-"`
	Status        Status      `json:"status"`
	OrderDate     time.Time   `json:"order_date"`
	DeliveryDate  *time.Time  `json:"delivery_date"`
	CreatedBy     uuid.UUID   `json:"created_by"`
	Items         []OrderItem `json:"items"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

// Transition moves the order to next, or returns ErrInvalidTransition.
func (o *Order) Transition(next Status) error {
	if !o.Status.CanTransition(next) {
		return ErrInvalidTransition
	}
	o.Status = next
	return nil
}

// Line is an input line for NewOrder.
type Line struct {
	ProductID      uuid.UUID
	VariantID      uuid.UUID
	Quantity       int
	UnitPriceMinor int64
}

// NewOrder builds a pending order from lines, computing each line total and the
// order total. It rejects empty input, non-positive quantities, negative prices
// and arithmetic overflow with ErrInvalidLine.
func NewOrder(owner uuid.UUID, lines []Line) (*Order, error) {
	if owner == uuid.Nil || len(lines) == 0 {
		return nil, ErrInvalidLine
	}
	o := &Order{CreatedBy: owner, Status: StatusPending, Items: make([]OrderItem, 0, len(lines))}
	for _, l := range lines {
		if l.ProductID == uuid.Nil || l.Quantity <= 0 || l.UnitPriceMinor < 0 {
			return nil, ErrInvalidLine
		}
		q := int64(l.Quantity)
		if l.UnitPriceMinor != 0 && q > (1<<63-1)/l.UnitPriceMinor {
			return nil, ErrInvalidLine
		}
		lineTotal := q * l.UnitPriceMinor
		if o.TotalAmount > (1<<63-1)-lineTotal {
			return nil, ErrInvalidLine
		}
		o.TotalAmount += lineTotal
		o.Items = append(o.Items, OrderItem{
			ProductID: l.ProductID, VariantID: l.VariantID, Quantity: l.Quantity, UnitPriceMinor: l.UnitPriceMinor, TotalMinor: lineTotal,
		})
	}
	o.SubtotalMinor = o.TotalAmount
	return o, nil
}
