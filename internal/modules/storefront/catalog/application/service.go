package application

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/storefront/catalog/port"
)

type Catalog struct {
	repo  port.Repository
	tx    commerceports.Transactor
	audit commerceports.Auditor
}

func NewCatalogService(repo port.Repository, tx commerceports.Transactor, audit commerceports.Auditor) *Catalog {
	return &Catalog{repo: repo, tx: tx, audit: audit}
}

func (s *Catalog) Categories(ctx context.Context, limit, offset int) ([]domain.Category, error) {
	return s.repo.Categories(ctx, limit, offset)
}

func (s *Catalog) CreateCategory(ctx context.Context, a commerce.Actor, name string) (c domain.Category, err error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 {
		return c, commerce.ErrInvalid
	}
	err = s.write(ctx, a, "category", "create", func(ctx context.Context) (uuid.UUID, error) {
		c, err = s.repo.InsertCategory(ctx, domain.Category{Name: name, CreatedBy: a.ID})
		return c.ID, err
	})
	return
}

func (s *Catalog) Products(ctx context.Context, category uuid.UUID, limit, offset int) ([]domain.Product, error) {
	return s.repo.Products(ctx, category, limit, offset)
}

func (s *Catalog) Get(ctx context.Context, id uuid.UUID) (domain.Details, error) {
	out := domain.Details{}
	var err error
	if out.Product, err = s.repo.FindProduct(ctx, id); err != nil {
		return out, err
	}
	if out.Images, err = s.repo.Images(ctx, id); err != nil {
		return out, err
	}
	if out.Variants, err = s.repo.Variants(ctx, id); err != nil {
		return out, err
	}
	out.Inventory, err = s.repo.Inventory(ctx, id)
	return out, err
}

func product(in port.ProductInput) (domain.Product, error) {
	p := domain.Product{Name: strings.TrimSpace(in.Name), Description: strings.TrimSpace(in.Description), CategoryID: in.CategoryID, BasePriceMinor: in.BasePriceMinor}
	if p.Name == "" || len(p.Name) > 150 || len(p.Description) > 4000 || p.CategoryID == uuid.Nil || p.BasePriceMinor < 0 || p.BasePriceMinor > domain.MaxPriceMinor {
		return p, commerce.ErrInvalid
	}
	return p, nil
}

func (s *Catalog) Create(ctx context.Context, a commerce.Actor, in port.ProductInput) (domain.Product, error) {
	p, err := product(in)
	if err != nil || in.Quantity < 0 || in.Quantity > 1_000_000_000 {
		return p, commerce.ErrInvalid
	}
	p.CreatedBy = a.ID
	err = s.write(ctx, a, "product", "create", func(ctx context.Context) (uuid.UUID, error) {
		p, err = s.repo.InsertProduct(ctx, p)
		if err != nil {
			return p.ID, err
		}
		return p.ID, s.repo.InitInventory(ctx, p.ID, in.Quantity)
	})
	return p, err
}

func (s *Catalog) Update(ctx context.Context, a commerce.Actor, id uuid.UUID, in port.ProductInput) (domain.Product, error) {
	p, err := product(in)
	if err != nil {
		return p, err
	}
	p.ID = id
	err = s.write(ctx, a, "product", "update", func(ctx context.Context) (uuid.UUID, error) {
		p, err = s.repo.UpdateProduct(ctx, p)
		return id, err
	})
	return p, err
}

func (s *Catalog) Archive(ctx context.Context, a commerce.Actor, id uuid.UUID) error {
	return s.write(ctx, a, "product", "archive", func(ctx context.Context) (uuid.UUID, error) {
		return id, s.repo.ArchiveProduct(ctx, id)
	})
}

func (s *Catalog) AddImage(ctx context.Context, a commerce.Actor, id uuid.UUID, img domain.Image) (domain.Image, error) {
	img = domain.Image{ProductID: id, ImageURL: strings.TrimSpace(img.ImageURL), IsPrimary: img.IsPrimary}
	u, err := url.Parse(img.ImageURL)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || len(img.ImageURL) > 255 {
		return img, commerce.ErrInvalid
	}
	err = s.write(ctx, a, "product_image", "create", func(ctx context.Context) (uuid.UUID, error) {
		img, err = s.repo.InsertImage(ctx, img)
		return img.ID, err
	})
	return img, err
}

func (s *Catalog) AddVariant(ctx context.Context, a commerce.Actor, id uuid.UUID, v domain.Variant) (domain.Variant, error) {
	v = domain.Variant{ProductID: id, VariantName: strings.TrimSpace(v.VariantName), VariantValue: strings.TrimSpace(v.VariantValue), PriceAdjustmentMinor: v.PriceAdjustmentMinor}
	if v.VariantName == "" || len(v.VariantName) > 100 || v.VariantValue == "" || len(v.VariantValue) > 100 ||
		v.PriceAdjustmentMinor < -domain.MaxPriceMinor || v.PriceAdjustmentMinor > domain.MaxPriceMinor {
		return v, commerce.ErrInvalid
	}
	err := s.write(ctx, a, "product_variant", "create", func(ctx context.Context) (uuid.UUID, error) {
		var err error
		v, err = s.repo.InsertVariant(ctx, v)
		return v.ID, err
	})
	return v, err
}

func (s *Catalog) Adjust(ctx context.Context, a commerce.Actor, id uuid.UUID, delta int64) (inv domain.Inventory, err error) {
	if delta == 0 || delta < -1_000_000_000 || delta > 1_000_000_000 {
		return inv, commerce.ErrInvalid
	}
	err = s.write(ctx, a, "inventory", "adjust", func(ctx context.Context) (uuid.UUID, error) {
		if _, e := s.repo.FindProduct(ctx, id); e != nil {
			return uuid.Nil, e
		}
		inv, err = s.repo.ChangeStock(ctx, id, delta)
		return inv.ID, err
	})
	return
}

func (s *Catalog) Price(ctx context.Context, productID, variantID uuid.UUID) (int64, error) {
	return s.repo.Quote(ctx, productID, variantID)
}

func (s *Catalog) Reserve(ctx context.Context, id uuid.UUID, quantity int) error {
	_, err := s.repo.ChangeStock(ctx, id, -int64(quantity))
	if errors.Is(err, commerce.ErrMissing) {
		return commerce.ErrConflict
	}
	return err
}

func (s *Catalog) Release(ctx context.Context, id uuid.UUID, quantity int) error {
	_, err := s.repo.ChangeStock(ctx, id, int64(quantity))
	return err
}

func (s *Catalog) write(ctx context.Context, a commerce.Actor, entity, action string, change func(context.Context) (uuid.UUID, error)) error {
	if err := a.Require(commerce.ManageCatalog); err != nil {
		return err
	}
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		id, err := change(ctx)
		if err != nil {
			return err
		}
		return s.audit.Record(ctx, commerce.AuditEvent{EntityType: entity, EntityID: id, Action: action, UserID: a.ID})
	})
}
