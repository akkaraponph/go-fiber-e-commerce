package persistence

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/domain"
)

type Repository struct{ repository.Store }

func (r Repository) Categories(ctx context.Context, limit, offset int) ([]domain.Category, error) {
	return repository.Many[domain.Category](r.Store, ctx, `SELECT * FROM categories WHERE deleted_at IS NULL ORDER BY name,id LIMIT ? OFFSET ?`, limit, offset)
}
func (r Repository) InsertCategory(ctx context.Context, c domain.Category) (domain.Category, error) {
	return repository.One[domain.Category](r.Store, ctx, `INSERT INTO categories(name,created_by) VALUES (?,?) RETURNING *`, c.Name, c.CreatedBy)
}
func (r Repository) Products(ctx context.Context, category uuid.UUID, limit, offset int) ([]domain.Product, error) {
	query := `SELECT * FROM products WHERE deleted_at IS NULL`
	args := []any{}
	if category != uuid.Nil {
		query += ` AND category_id=?`
		args = append(args, category)
	}
	return repository.Many[domain.Product](r.Store, ctx, query+` ORDER BY created_at DESC,id LIMIT ? OFFSET ?`, append(args, limit, offset)...)
}
func (r Repository) FindProduct(ctx context.Context, id uuid.UUID) (domain.Product, error) {
	return repository.One[domain.Product](r.Store, ctx, `SELECT * FROM products WHERE id=? AND deleted_at IS NULL`, id)
}
func (r Repository) Images(ctx context.Context, id uuid.UUID) ([]domain.Image, error) {
	return repository.Many[domain.Image](r.Store, ctx, `SELECT * FROM product_images WHERE product_id=? AND deleted_at IS NULL ORDER BY is_primary DESC,created_at,id`, id)
}
func (r Repository) Variants(ctx context.Context, id uuid.UUID) ([]domain.Variant, error) {
	return repository.Many[domain.Variant](r.Store, ctx, `SELECT * FROM product_variants WHERE product_id=? AND deleted_at IS NULL ORDER BY variant_name,variant_value,id`, id)
}
func (r Repository) Inventory(ctx context.Context, id uuid.UUID) (domain.Inventory, error) {
	return repository.One[domain.Inventory](r.Store, ctx, `SELECT * FROM inventories WHERE product_id=? AND deleted_at IS NULL`, id)
}
func (r Repository) InsertProduct(ctx context.Context, p domain.Product) (domain.Product, error) {
	return repository.One[domain.Product](r.Store, ctx, `INSERT INTO products (name,description,category_id,base_price_minor,created_by)
		SELECT ?,?,id,?,? FROM categories WHERE id=? AND deleted_at IS NULL RETURNING *`, p.Name, p.Description, p.BasePriceMinor, p.CreatedBy, p.CategoryID)
}
func (r Repository) UpdateProduct(ctx context.Context, p domain.Product) (domain.Product, error) {
	if _, err := repository.One[domain.Product](r.Store, ctx, `SELECT id FROM products WHERE id=? AND deleted_at IS NULL FOR UPDATE`, p.ID); err != nil {
		return domain.Product{}, err
	}
	return repository.One[domain.Product](r.Store, ctx, `UPDATE products p SET name=?,description=?,category_id=c.id,base_price_minor=?,updated_at=now()
		FROM categories c WHERE p.id=? AND p.deleted_at IS NULL AND c.id=? AND c.deleted_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM product_variants v WHERE v.product_id=p.id AND v.deleted_at IS NULL AND v.price_adjustment_minor + ? < 0)
		RETURNING p.*`, p.Name, p.Description, p.BasePriceMinor, p.ID, p.CategoryID, p.BasePriceMinor)
}
func (r Repository) ArchiveProduct(ctx context.Context, id uuid.UUID) error {
	return r.Change(ctx, `UPDATE products SET deleted_at=now(),updated_at=now() WHERE id=? AND deleted_at IS NULL`, id)
}
func (r Repository) InsertImage(ctx context.Context, img domain.Image) (domain.Image, error) {
	if _, err := repository.One[domain.Product](r.Store, ctx, `SELECT id FROM products WHERE id=? AND deleted_at IS NULL FOR UPDATE`, img.ProductID); err != nil {
		return domain.Image{}, err
	}
	if img.IsPrimary {
		if err := r.Exec(ctx, `UPDATE product_images SET is_primary=false,updated_at=now()
			WHERE product_id=? AND is_primary AND deleted_at IS NULL`, img.ProductID); err != nil {
			return domain.Image{}, err
		}
	}
	return repository.One[domain.Image](r.Store, ctx, `INSERT INTO product_images(product_id,image_url,is_primary) VALUES (?,?,?) RETURNING *`, img.ProductID, img.ImageURL, img.IsPrimary)
}
func (r Repository) InsertVariant(ctx context.Context, v domain.Variant) (domain.Variant, error) {
	p, err := repository.One[domain.Product](r.Store, ctx, `SELECT base_price_minor FROM products WHERE id=? AND deleted_at IS NULL FOR UPDATE`, v.ProductID)
	if err != nil {
		return domain.Variant{}, err
	}
	if p.BasePriceMinor+v.PriceAdjustmentMinor < 0 {
		return domain.Variant{}, commerce.ErrInvalid
	}
	return repository.One[domain.Variant](r.Store, ctx, `INSERT INTO product_variants(product_id,variant_name,variant_value,price_adjustment_minor)
		VALUES (?,?,?,?) RETURNING *`, v.ProductID, v.VariantName, v.VariantValue, v.PriceAdjustmentMinor)
}
func (r Repository) InitInventory(ctx context.Context, id uuid.UUID, quantity int64) error {
	return r.Exec(ctx, `INSERT INTO inventories(product_id,quantity) VALUES (?,?)`, id, quantity)
}
func (r Repository) ChangeStock(ctx context.Context, id uuid.UUID, delta int64) (domain.Inventory, error) {
	inv, err := repository.One[domain.Inventory](r.Store, ctx, `UPDATE inventories SET quantity=quantity+?,updated_at=now()
		WHERE product_id=? AND deleted_at IS NULL AND quantity+? >= 0 RETURNING *`, delta, id, delta)
	if errors.Is(err, commerce.ErrMissing) {
		return inv, commerce.ErrConflict
	}
	return inv, err
}
func (r Repository) Quote(ctx context.Context, productID, variantID uuid.UUID) (int64, error) {
	type quote struct{ Price int64 }
	if variantID == uuid.Nil {
		q, err := repository.One[quote](r.Store, ctx, `SELECT base_price_minor AS price FROM products
			WHERE id=? AND deleted_at IS NULL FOR SHARE`, productID)
		return q.Price, err
	}
	q, err := repository.One[quote](r.Store, ctx, `SELECT p.base_price_minor+v.price_adjustment_minor AS price
		FROM products p JOIN product_variants v ON v.product_id=p.id
		WHERE p.id=? AND v.id=? AND p.deleted_at IS NULL AND v.deleted_at IS NULL FOR SHARE OF p`, productID, variantID)
	return q.Price, err
}
