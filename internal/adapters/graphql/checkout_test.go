package graphql

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/order/domain"
)

type checkoutFunc func(context.Context, uuid.UUID, ports.CheckoutOptions) (*domain.Order, error)

func (f checkoutFunc) CheckoutWithDetails(ctx context.Context, owner uuid.UUID, opts ports.CheckoutOptions) (*domain.Order, error) {
	return f(ctx, owner, opts)
}

func TestCheckoutPassesAuthenticatedOwnerAndDeadline(t *testing.T) {
	owner, id := uuid.New(), uuid.New()
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		middleware.SetUserID(c, owner)
		return c.Next()
	})
	app.Post("/graphql", Handler(nil, checkoutFunc(func(ctx context.Context, gotOwner uuid.UUID, opts ports.CheckoutOptions) (*domain.Order, error) {
		if gotOwner != owner || opts.CouponCode != "LEARN10" || opts.Billing != nil || opts.Shipping != nil {
			t.Errorf("checkout received owner=%s options=%+v", gotOwner, opts)
		}
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) <= 0 || time.Until(deadline) > requestTimeout {
			t.Errorf("invalid checkout deadline %v", deadline)
		}
		return &domain.Order{ID: id, Status: domain.StatusPending, SubtotalMinor: 10000000000,
			DiscountMinor: 1000000000, TotalAmount: 9000000000}, nil
	})))
	status, out := request(t, app, `mutation($code: String){checkout(couponCode:$code){id status subtotalMinor discountMinor totalMinor}}`, map[string]any{"code": "LEARN10"})
	got, _ := out.Data["checkout"].(map[string]any)
	if status != 200 || len(out.Errors) != 0 || got["id"] != id.String() || got["status"] != "pending" ||
		got["subtotalMinor"] != "10000000000" || got["discountMinor"] != "1000000000" || got["totalMinor"] != "9000000000" {
		t.Fatalf("checkout status=%d response=%+v", status, out)
	}
}

func TestCheckoutRejectsUnauthorizedAndInvalidOperations(t *testing.T) {
	for _, tc := range []struct {
		name, query, code string
		authenticated     bool
	}{
		{"anonymous", `mutation{checkout{id}}`, "UNAUTHENTICATED", false},
		{"caller-supplied owner", `mutation{checkout(ownerId:"someone-else"){id}}`, "BAD_USER_INPUT", true},
		{"multiple checkout fields", `mutation{a:checkout{id} b:checkout{id}}`, "COMPLEXITY_LIMIT_EXCEEDED", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			if tc.authenticated {
				app.Use(func(c fiber.Ctx) error {
					middleware.SetUserID(c, uuid.New())
					return c.Next()
				})
			}
			app.Post("/graphql", Handler(nil, checkoutFunc(func(context.Context, uuid.UUID, ports.CheckoutOptions) (*domain.Order, error) {
				t.Error("invalid operation reached the order port")
				return nil, errors.New("unexpected call")
			})))
			_, out := request(t, app, tc.query, nil)
			if len(out.Errors) != 1 || out.Errors[0].Extensions["code"] != tc.code || out.Data["checkout"] != nil {
				t.Fatalf("result %+v", out)
			}
		})
	}
}

func TestCheckoutErrorCodes(t *testing.T) {
	for _, tc := range []struct {
		code, message string
		err           error
	}{
		{"CART_EMPTY", "no items in the active cart", ports.ErrNoActiveCart},
		{"CART_EMPTY", "no items in the active cart", ports.ErrEmptyCart},
		{"BAD_USER_INPUT", "invalid checkout", commerce.ErrInvalid},
		{"BAD_USER_INPUT", "invalid checkout", domain.ErrInvalidLine},
		{"NOT_FOUND", "a checkout item is unavailable", commerce.ErrMissing},
		{"CONFLICT", "checkout conflicts with current store state", commerce.ErrConflict},
		{"INTERNAL", "internal server error", errors.New("private SQL detail")},
	} {
		t.Run(tc.err.Error(), func(t *testing.T) {
			app := fiber.New()
			app.Use(func(c fiber.Ctx) error {
				middleware.SetUserID(c, uuid.New())
				return c.Next()
			})
			app.Post("/graphql", Handler(nil, checkoutFunc(func(_ context.Context, _ uuid.UUID, opts ports.CheckoutOptions) (*domain.Order, error) {
				if opts.CouponCode != "" {
					t.Errorf("unexpected coupon %q", opts.CouponCode)
				}
				return &domain.Order{ID: uuid.New()}, tc.err
			})))
			status, out := request(t, app, `mutation{checkout{id}}`, nil)
			if status != 200 || len(out.Errors) != 1 || out.Errors[0].Extensions["code"] != tc.code ||
				out.Errors[0].Message != tc.message || out.Data["checkout"] != nil {
				t.Fatalf("checkout status=%d response=%+v", status, out)
			}
		})
	}
}
