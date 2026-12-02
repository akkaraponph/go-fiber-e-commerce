package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/shopping_cart/port"
)

var ErrInvalidInput = errors.New("invalid cart input")

type cartService struct {
	repo    port.CartRepository
	pricing port.Pricing
}

func NewCartService(repo port.CartRepository) port.CartService {
	return &cartService{repo: repo}
}

func NewStoreCartService(repo port.EditableRepository, pricing port.Pricing) port.EditableCartService {
	return &storeCart{cartService: &cartService{repo: repo, pricing: pricing}, editable: repo}
}

type storeCart struct {
	*cartService
	editable port.EditableRepository
}

func (s *storeCart) Active(ctx context.Context, actor uuid.UUID) (*domain.Cart, error) {
	return s.editable.FindActive(ctx, actor)
}

func (s *storeCart) SetQuantity(ctx context.Context, actor, cart, id uuid.UUID, quantity int) (*domain.CartItem, error) {
	if quantity < 1 || quantity > 10_000 {
		return nil, ErrInvalidInput
	}
	if _, err := s.owned(ctx, actor, cart); err != nil {
		return nil, err
	}
	return s.editable.SetQuantity(ctx, cart, id, quantity)
}

func (s *storeCart) RemoveItem(ctx context.Context, actor, cart, id uuid.UUID) error {
	if _, err := s.owned(ctx, actor, cart); err != nil {
		return err
	}
	return s.editable.RemoveItem(ctx, cart, id)
}

func (s *cartService) Create(ctx context.Context, actor uuid.UUID) (*domain.Cart, error) {
	if actor == uuid.Nil {
		return nil, ErrInvalidInput
	}
	c := &domain.Cart{UserID: actor, Status: domain.StatusActive}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// owned loads a cart and hides carts that belong to someone else.
func (s *cartService) owned(ctx context.Context, actor, id uuid.UUID) (*domain.Cart, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.UserID != actor {
		return nil, port.ErrNotFound
	}
	return c, nil
}

func (s *cartService) GetByID(ctx context.Context, actor, id uuid.UUID) (*domain.Cart, error) {
	return s.owned(ctx, actor, id)
}

func (s *cartService) AddItem(ctx context.Context, actor, cartID uuid.UUID, in port.AddItemInput) (*domain.CartItem, error) {
	if in.ProductID == uuid.Nil || in.Quantity <= 0 || in.Quantity > 10_000 || (s.pricing == nil && in.UnitPriceMinor < 0) {
		return nil, ErrInvalidInput
	}
	if _, err := s.owned(ctx, actor, cartID); err != nil {
		return nil, err
	}
	if s.pricing != nil {
		price, err := s.pricing.Price(ctx, in.ProductID, in.VariantID)
		if err != nil {
			return nil, err
		}
		in.UnitPriceMinor = price
	}
	item := &domain.CartItem{
		CartID: cartID, ProductID: in.ProductID, VariantID: in.VariantID,
		Quantity: in.Quantity, UnitPriceMinor: in.UnitPriceMinor,
	}
	if err := s.repo.AddItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *cartService) CheckoutActive(ctx context.Context, userID uuid.UUID) (api.Snapshot, error) {
	c, err := s.repo.CheckoutActive(ctx, userID)
	if err != nil {
		return api.Snapshot{}, err
	}
	snap := api.Snapshot{CartID: c.ID, Lines: make([]api.Line, 0, len(c.Items))}
	for _, it := range c.Items {
		snap.Lines = append(snap.Lines, api.Line{
			ProductID: it.ProductID, VariantID: it.VariantID, Quantity: it.Quantity, UnitPriceMinor: it.UnitPriceMinor,
		})
	}
	return snap, nil
}
