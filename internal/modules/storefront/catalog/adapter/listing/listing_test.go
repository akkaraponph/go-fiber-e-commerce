package listing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/adapter/listing"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/api"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/domain"
)

type source struct {
	rows []domain.Product
	err  error
}

func (s source) Products(context.Context, uuid.UUID, int, int) ([]domain.Product, error) {
	return s.rows, s.err
}

func TestListingMapsProductsToSummaries(t *testing.T) {
	id := uuid.New()
	got, err := listing.New(source{rows: []domain.Product{{ID: id, Name: "bag", Description: "x", BasePriceMinor: 5}}}).
		Products(context.Background(), uuid.Nil, 1, 0)
	if err != nil || len(got) != 1 || got[0] != (api.ProductSummary{ID: id, Name: "bag", BasePriceMinor: 5}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestListingPropagatesErrors(t *testing.T) {
	want := errors.New("boom")
	if _, err := listing.New(source{err: want}).Products(context.Background(), uuid.Nil, 1, 0); !errors.Is(err, want) {
		t.Fatalf("err = %v", err)
	}
}
