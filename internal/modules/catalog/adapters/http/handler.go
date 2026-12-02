package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/middleware"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/web"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/catalog/domain"
)

func Register(r fiber.Router, s ports.Catalog) {
	r.Get("/categories", func(c fiber.Ctx) error {
		l, o := web.Page(c)
		rows, err := s.Categories(c.Context(), l, o)
		return web.Reply(c, 200, rows, err)
	})
	r.Post("/categories", middleware.RequireUser(), func(c fiber.Ctx) error {
		return web.Input(c, func(in struct {
			Name string `json:"name"`
		}) error {
			out, err := s.CreateCategory(c.Context(), web.Actor(c), in.Name)
			return web.Reply(c, 201, out, err)
		})
	})
	r.Get("/products", func(c fiber.Ctx) error {
		var cat uuid.UUID
		if q := c.Query("category_id"); q != "" {
			var err error
			cat, err = uuid.Parse(q)
			if err != nil || cat == uuid.Nil {
				return web.Error(commerce.ErrInvalid)
			}
		}
		l, o := web.Page(c)
		rows, err := s.Products(c.Context(), cat, l, o)
		return web.Reply(c, 200, rows, err)
	})
	r.Get("/products/:id", func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		out, err := s.Get(c.Context(), id)
		return web.Reply(c, 200, out, err)
	})
	r.Post("/products", middleware.RequireUser(), func(c fiber.Ctx) error {
		return web.Input(c, func(in ports.ProductInput) error {
			out, err := s.Create(c.Context(), web.Actor(c), in)
			return web.Reply(c, 201, out, err)
		})
	})
	r.Put("/products/:id", middleware.RequireUser(), func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		return web.Input(c, func(in ports.ProductInput) error {
			out, err := s.Update(c.Context(), web.Actor(c), id, in)
			return web.Reply(c, 200, out, err)
		})
	})
	r.Delete("/products/:id", middleware.RequireUser(), func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		if err := s.Archive(c.Context(), web.Actor(c), id); err != nil {
			return web.Error(err)
		}
		return c.SendStatus(204)
	})
	r.Post("/products/:id/images", middleware.RequireUser(), func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		return web.Input(c, func(in domain.Image) error {
			out, err := s.AddImage(c.Context(), web.Actor(c), id, in)
			return web.Reply(c, 201, out, err)
		})
	})
	r.Post("/products/:id/variants", middleware.RequireUser(), func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		return web.Input(c, func(in domain.Variant) error {
			out, err := s.AddVariant(c.Context(), web.Actor(c), id, in)
			return web.Reply(c, 201, out, err)
		})
	})
	r.Post("/products/:id/inventory/adjustments", middleware.RequireUser(), func(c fiber.Ctx) error {
		id, err := web.ID(c, "id")
		if err != nil {
			return err
		}
		return web.Input(c, func(in struct {
			Delta int64 `json:"delta"`
		}) error {
			out, err := s.Adjust(c.Context(), web.Actor(c), id, in.Delta)
			return web.Reply(c, 200, out, err)
		})
	})
}
