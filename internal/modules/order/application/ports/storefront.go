package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/domain"
)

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

type Storefront interface {
	OrderService
	api.Purchases
	CheckoutWithDetails(ctx context.Context, owner uuid.UUID, in CheckoutOptions) (*domain.Order, error)
	Pay(ctx context.Context, owner, id uuid.UUID, method string) (domain.Payment, error)
	Ship(ctx context.Context, actor commerce.Actor, id uuid.UUID, in Fulfillment) (*domain.Order, error)
	Deliver(ctx context.Context, actor commerce.Actor, id uuid.UUID) (*domain.Order, error)
	StaffOrders(ctx context.Context, actor commerce.Actor, status domain.Status, limit, offset int) (Page[domain.Order], error)
	Details(ctx context.Context, actor commerce.Actor, id uuid.UUID) (domain.Details, error)
}

type OrderDetailsRepository interface {
	api.Purchases
	StaffOrders(context.Context, domain.Status, int, int) (Page[domain.Order], error)
	Lock(context.Context, uuid.UUID) error
	SaveBilling(context.Context, domain.BillingInfo) error
	SaveShipping(context.Context, domain.ShippingInfo) error
	SavePayment(context.Context, domain.Payment) (domain.Payment, error)
	Payment(context.Context, uuid.UUID) (domain.Payment, error)
	Details(context.Context, uuid.UUID) (domain.Details, error)
	MarkShipped(context.Context, uuid.UUID, Fulfillment) error
	MarkDelivered(context.Context, uuid.UUID) error
}

type PaymentGateway interface {
	Charge(ctx context.Context, orderID uuid.UUID, amount int64, method string) (reference string, err error)
}
