package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
)

var ErrInvalidInput = errors.New("invalid cart input")

type cartService struct{ repo ports.CartRepository }

func NewCartService(repo ports.CartRepository) ports.CartService {
	return &cartService{repo: repo}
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
		return nil, ports.ErrNotFound
	}
	return c, nil
}

func (s *cartService) GetByID(ctx context.Context, actor, id uuid.UUID) (*domain.Cart, error) {
	return s.owned(ctx, actor, id)
}

func (s *cartService) AddItem(ctx context.Context, actor, cartID uuid.UUID, in ports.AddItemInput) (*domain.CartItem, error) {
	if in.ProductID == uuid.Nil || in.Quantity <= 0 || in.UnitPriceMinor < 0 {
		return nil, ErrInvalidInput
	}
	if _, err := s.owned(ctx, actor, cartID); err != nil {
		return nil, err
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
