package service

import (
	"context"
	"errors"
	"math"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	catalog "github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/api"
	marketing "github.com/refactorroom/go-fiber-e-commerce/internal/modules/marketing/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/domain"
)

type Catalog interface {
	catalog.Pricing
	catalog.Stock
}

type Storefront struct {
	*orderService
	details  ports.OrderDetailsRepository
	catalog  Catalog
	coupons  marketing.Coupons
	payments ports.PaymentGateway
	audit    commerce.Auditor
}

func NewStorefront(repo ports.OrderRepository, carts ports.CartReader, tx ports.Transactor,
	details ports.OrderDetailsRepository, catalog Catalog, coupons marketing.Coupons,
	payments ports.PaymentGateway, audit commerce.Auditor) *Storefront {
	return &Storefront{orderService: &orderService{repo: repo, carts: carts, tx: tx},
		details: details, catalog: catalog, coupons: coupons, payments: payments, audit: audit}
}

func (s *Storefront) Create(ctx context.Context, owner uuid.UUID, in ports.CreateOrderInput) (out *domain.Order, err error) {
	if owner == uuid.Nil || in.TotalAmount != 0 {
		return nil, commerce.ErrInvalid
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var e error
		out, e = s.purchase(ctx, owner, slices.Clone(in.Items), in.CheckoutOptions)
		return e
	})
	return
}

func (s *Storefront) Checkout(ctx context.Context, owner uuid.UUID) (*domain.Order, error) {
	return s.CheckoutWithDetails(ctx, owner, ports.CheckoutOptions{})
}

func (s *Storefront) CheckoutWithDetails(ctx context.Context, owner uuid.UUID, in ports.CheckoutOptions) (out *domain.Order, err error) {
	if owner == uuid.Nil {
		return nil, commerce.ErrInvalid
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		cart, err := s.carts.CheckoutActiveCart(ctx, owner)
		if err != nil {
			return err
		}
		if len(cart) == 0 {
			return ports.ErrEmptyCart
		}
		lines := make([]ports.PurchaseLine, 0, len(cart))
		for _, l := range cart {
			lines = append(lines, ports.PurchaseLine{ProductID: l.ProductID, VariantID: l.VariantID, Quantity: l.Quantity})
		}
		out, err = s.purchase(ctx, owner, lines, in)
		return err
	})
	return
}

func checkoutDetails(in ports.CheckoutOptions) (*domain.BillingInfo, domain.ShippingInfo, error) {
	var b *domain.BillingInfo
	if raw := in.Billing; raw != nil {
		b = &domain.BillingInfo{Address: strings.TrimSpace(raw.Address), Phone: strings.TrimSpace(raw.Phone),
			Email: strings.TrimSpace(raw.Email), Method: strings.TrimSpace(raw.Method)}
		e, err := mail.ParseAddress(b.Email)
		if err != nil || e.Address != b.Email || len(b.Email) > 254 || b.Address == "" || len(b.Address) > 255 ||
			b.Phone == "" || len(b.Phone) > 30 || b.Method == "" || len(b.Method) > 50 {
			return nil, domain.ShippingInfo{}, commerce.ErrInvalid
		}
	}
	sh := domain.ShippingInfo{Method: "pickup"}
	if raw := in.Shipping; raw != nil {
		sh.Method = strings.TrimSpace(raw.Method)
		sh.Address = strings.TrimSpace(raw.Address)
		// The learning store offers free pickup and one flat-price delivery method.
		switch sh.Method {
		case "pickup":
		case "standard":
			if sh.Address == "" {
				return nil, sh, commerce.ErrInvalid
			}
			sh.ShippingCostMinor = 500
		default:
			return nil, sh, commerce.ErrInvalid
		}
		if len(sh.Address) > 255 {
			return nil, sh, commerce.ErrInvalid
		}
	}
	return b, sh, nil
}

func (s *Storefront) purchase(ctx context.Context, owner uuid.UUID, items []ports.PurchaseLine, in ports.CheckoutOptions) (*domain.Order, error) {
	if len(items) == 0 || len(items) > 100 || len(in.CouponCode) > 50 {
		return nil, commerce.ErrInvalid
	}
	billing, shipping, err := checkoutDetails(in)
	if err != nil {
		return nil, err
	}
	// Lock inventory in product-ID order in both checkout and cancellation.
	slices.SortStableFunc(items, func(a, b ports.PurchaseLine) int { return strings.Compare(a.ProductID.String(), b.ProductID.String()) })
	lines := make([]domain.Line, 0, len(items))
	for _, it := range items {
		if it.ProductID == uuid.Nil || it.Quantity < 1 || it.Quantity > 10_000 {
			return nil, commerce.ErrInvalid
		}
		price, err := s.catalog.Price(ctx, it.ProductID, it.VariantID)
		if err != nil {
			return nil, err
		}
		if err := s.catalog.Reserve(ctx, it.ProductID, it.Quantity); err != nil {
			return nil, err
		}
		lines = append(lines, domain.Line{ProductID: it.ProductID, VariantID: it.VariantID, Quantity: it.Quantity, UnitPriceMinor: price})
	}
	o, err := domain.NewOrder(owner, lines)
	if err != nil {
		return nil, err
	}
	o.StockReserved = true
	o.ShippingMinor = shipping.ShippingCostMinor
	var couponID uuid.UUID
	if strings.TrimSpace(in.CouponCode) != "" {
		couponID, o.DiscountMinor, err = s.coupons.Quote(ctx, in.CouponCode, o.SubtotalMinor)
		if errors.Is(err, commerce.ErrMissing) {
			return nil, commerce.ErrInvalid
		}
		if err != nil {
			return nil, err
		}
	}
	total := o.SubtotalMinor - o.DiscountMinor
	if total < 0 || total > math.MaxInt64-o.ShippingMinor {
		return nil, commerce.ErrInvalid
	}
	o.TotalAmount = total + o.ShippingMinor
	if err := s.repo.Create(ctx, o); err != nil {
		return nil, err
	}
	if couponID != uuid.Nil {
		if err := s.coupons.Apply(ctx, o.ID, couponID, o.DiscountMinor); err != nil {
			return nil, err
		}
	}
	if billing != nil {
		billing.OrderID, billing.UserID = o.ID, owner
		if err := s.details.SaveBilling(ctx, *billing); err != nil {
			return nil, err
		}
	}
	shipping.OrderID = o.ID
	if err := s.details.SaveShipping(ctx, shipping); err != nil {
		return nil, err
	}
	return o, s.record(ctx, owner, o.ID, "create")
}

func (s *Storefront) Cancel(ctx context.Context, owner, id uuid.UUID) (out *domain.Order, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if _, err := s.owned(ctx, owner, id); err != nil {
			return err
		}
		if err := s.details.Lock(ctx, id); err != nil {
			return err
		}
		o, err := s.owned(ctx, owner, id)
		if err != nil {
			return err
		}
		if err := s.transition(ctx, o, domain.StatusCancelled); err != nil {
			return err
		}
		if o.StockReserved {
			slices.SortStableFunc(o.Items, func(a, b domain.OrderItem) int { return strings.Compare(a.ProductID.String(), b.ProductID.String()) })
			for _, it := range o.Items {
				if err := s.catalog.Release(ctx, it.ProductID, it.Quantity); err != nil {
					return err
				}
			}
		}
		if err := s.coupons.Cancel(ctx, id); err != nil {
			return err
		}
		if err := s.record(ctx, owner, id, "cancel"); err != nil {
			return err
		}
		out, err = s.repo.FindByID(ctx, id)
		return err
	})
	return
}

func (s *Storefront) Pay(ctx context.Context, owner, id uuid.UUID, method string) (out domain.Payment, err error) {
	if method != "demo" {
		return out, commerce.ErrInvalid
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if _, err := s.owned(ctx, owner, id); err != nil {
			return err
		}
		if err := s.details.Lock(ctx, id); err != nil {
			return err
		}
		o, err := s.owned(ctx, owner, id)
		if err != nil {
			return err
		}
		switch o.Status {
		case domain.StatusPaid, domain.StatusShipped, domain.StatusDelivered:
			out, err = s.details.Payment(ctx, id)
			return err
		}
		if err := s.transition(ctx, o, domain.StatusPaid); err != nil {
			return err
		}
		ref, err := s.payments.Charge(ctx, id, o.TotalAmount, method)
		if err != nil {
			return err
		}
		out, err = s.details.SavePayment(ctx, domain.Payment{OrderID: id, PaymentMethod: method,
			AmountMinor: o.TotalAmount, Status: "captured", TransactionID: ref})
		if err != nil {
			return err
		}
		return s.record(ctx, owner, id, "pay")
	})
	return
}

func (s *Storefront) Ship(ctx context.Context, a commerce.Actor, id uuid.UUID, in ports.Fulfillment) (*domain.Order, error) {
	in.TrackingNumber = strings.TrimSpace(in.TrackingNumber)
	if len(in.TrackingNumber) > 150 || (in.EstimatedDeliveryDate != nil && in.EstimatedDeliveryDate.Before(time.Now())) {
		return nil, commerce.ErrInvalid
	}
	return s.fulfill(ctx, a, id, domain.StatusShipped, func(ctx context.Context) error {
		return s.details.MarkShipped(ctx, id, in)
	})
}

func (s *Storefront) Deliver(ctx context.Context, a commerce.Actor, id uuid.UUID) (*domain.Order, error) {
	return s.fulfill(ctx, a, id, domain.StatusDelivered, func(ctx context.Context) error {
		return s.details.MarkDelivered(ctx, id)
	})
}

func (s *Storefront) fulfill(ctx context.Context, a commerce.Actor, id uuid.UUID, to domain.Status, change func(context.Context) error) (out *domain.Order, err error) {
	if err := a.Require(commerce.ManageOrders); err != nil {
		return nil, err
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.details.Lock(ctx, id); err != nil {
			return err
		}
		o, err := s.repo.FindByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.transition(ctx, o, to); err != nil {
			return err
		}
		if err := change(ctx); err != nil {
			return err
		}
		if err := s.record(ctx, a.ID, id, string(to)); err != nil {
			return err
		}
		out, err = s.repo.FindByID(ctx, id)
		return err
	})
	return
}

func (s *Storefront) Details(ctx context.Context, a commerce.Actor, id uuid.UUID) (domain.Details, error) {
	o, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return domain.Details{}, err
	}
	if o.CreatedBy != a.ID && a.Require(commerce.ManageOrders) != nil {
		return domain.Details{}, ports.ErrNotFound
	}
	return s.details.Details(ctx, id)
}

func (s *Storefront) DeliveredProduct(ctx context.Context, owner, product uuid.UUID) (bool, error) {
	return s.details.DeliveredProduct(ctx, owner, product)
}
func (s *Storefront) DeliveryDate(ctx context.Context, owner, id uuid.UUID) (time.Time, error) {
	return s.details.DeliveryDate(ctx, owner, id)
}

func (s *Storefront) transition(ctx context.Context, o *domain.Order, to domain.Status) error {
	from := o.Status
	if err := o.Transition(to); err != nil {
		return err
	}
	return s.repo.UpdateStatus(ctx, o.ID, from, to)
}

func (s *Storefront) record(ctx context.Context, actor, id uuid.UUID, action string) error {
	return s.audit.Record(ctx, commerce.AuditEvent{EntityType: "order", EntityID: id, Action: action, UserID: actor})
}

func (s *Storefront) StaffOrders(ctx context.Context, a commerce.Actor, status domain.Status, limit, offset int) (ports.Page[domain.Order], error) {
	if err := a.Require(commerce.ManageOrders); err != nil {
		return ports.Page[domain.Order]{}, err
	}
	switch status {
	case "", domain.StatusPending, domain.StatusPaid, domain.StatusShipped, domain.StatusDelivered, domain.StatusCancelled:
	default:
		return ports.Page[domain.Order]{}, commerce.ErrInvalid
	}
	return s.details.StaffOrders(ctx, status, limit, offset)
}
