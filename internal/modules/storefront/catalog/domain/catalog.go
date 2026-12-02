package domain

import (
	"github.com/google/uuid"
)

const MaxPriceMinor int64 = 1_000_000_000_000

type Category struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedBy uuid.UUID `json:"created_by"`
}

type Product struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	CategoryID     uuid.UUID `json:"category_id"`
	BasePriceMinor int64     `json:"base_price_minor"`
	CreatedBy      uuid.UUID `json:"created_by"`
}

type Image struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	ImageURL  string    `json:"image_url"`
	IsPrimary bool      `json:"is_primary"`
}

type Variant struct {
	ID                   uuid.UUID `json:"id"`
	ProductID            uuid.UUID `json:"product_id"`
	VariantName          string    `json:"variant_name"`
	VariantValue         string    `json:"variant_value"`
	PriceAdjustmentMinor int64     `json:"price_adjustment_minor"`
}

type Inventory struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int64     `json:"quantity"`
}

type Details struct {
	Product
	Images    []Image   `json:"images"`
	Variants  []Variant `json:"variants"`
	Inventory Inventory `json:"inventory"`
}
