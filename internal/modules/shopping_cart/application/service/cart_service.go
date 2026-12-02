package service

import (
	"context"
	"errors"

	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/application/ports"
	"github.com/billowdev/go-fiber-e-commerce/internal/modules/shopping_cart/domain"
	"github.com/google/uuid"
)

const StatusActive = "active"

var ErrInvalidInput = errors.New("invalid cart input")

type cartService struct{ repo ports.CartRepository }

func NewCartService(repo ports.CartRepository) ports.CartService {
	return &cartService{repo: repo}
}

func (s *cartService) Create(ctx context.Context, userID uuid.UUID) (*domain.Cart, error) {
	if userID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	c := &domain.Cart{UserID: userID, Status: StatusActive}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *cartService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Cart, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *cartService) AddItem(ctx context.Context, cartID uuid.UUID, in ports.AddItemInput) (*domain.CartItem, error) {
	if in.ProductID == uuid.Nil || in.Quantity <= 0 || in.UnitPrice < 0 {
		return nil, ErrInvalidInput
	}
	if _, err := s.repo.FindByID(ctx, cartID); err != nil {
		return nil, err
	}
	item := &domain.CartItem{
		CartID: cartID, ProductID: in.ProductID, VariantID: in.VariantID,
		Quantity: in.Quantity, UnitPrice: in.UnitPrice,
	}
	if err := s.repo.AddItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}
