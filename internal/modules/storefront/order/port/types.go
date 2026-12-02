// Package ports declares the order module's inbound (use case) and outbound
// (driven) ports. It depends only on the domain.
package port

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/order/domain"
)

// Page is one page of results. The generic GORM-based helper in
// pkg/helpers/pagination cannot be used from the application layer without
// importing GORM, so the module owns this small type.
type Page[T any] struct {
	Items  []T   `json:"rows"`
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

var (
	ErrNotFound     = errors.New("order not found")
	ErrConflict     = errors.New("order was modified concurrently")
	ErrEmptyCart    = errors.New("cart has no items")
	ErrNoActiveCart = errors.New("no active cart")
)

// CreateOrderInput creates an order without a cart. TotalAmount is in minor units.
type CreateOrderInput struct {
	TotalAmount int64          `json:"total_amount"`
	Items       []PurchaseLine `json:"items"`
	CheckoutOptions
}

// CartLine is one line of a checked-out cart. Money is in minor units.
type CartLine struct {
	ProductID      uuid.UUID
	VariantID      uuid.UUID
	Quantity       int
	UnitPriceMinor int64
}

type PurchaseLine struct {
	ProductID uuid.UUID `json:"product_id"`
	VariantID uuid.UUID `json:"variant_id"`
	Quantity  int       `json:"quantity"`
}

type CheckoutOptions struct {
	CouponCode string               `json:"coupon_code"`
	Billing    *domain.BillingInfo  `json:"billing"`
	Shipping   *domain.ShippingInfo `json:"shipping"`
}

type Fulfillment struct {
	TrackingNumber        string     `json:"tracking_number"`
	EstimatedDeliveryDate *time.Time `json:"estimated_delivery_date"`
}
