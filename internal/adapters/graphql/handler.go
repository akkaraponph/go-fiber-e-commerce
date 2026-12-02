package graphql

import (
	"context"
	"net/http"

	gql "github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

const maxBodyBytes = 1 << 20

// Handler returns the GraphQL endpoint and keeps business dependencies behind ports.
func Handler(reader ProductReader) fiber.Handler {
	cfg := Config{Resolvers: &Resolver{ProductsReader: reader}}
	cfg.Complexity.Query.Products = func(child int, _ *string, limit, _ *int) int {
		if limit == nil || *limit < 1 || *limit > 100 {
			return 1
		}
		return 1 + *limit*child
	}
	server := handler.New(NewExecutableSchema(cfg))
	server.AddTransport(transport.POST{})
	server.Use(extension.FixedComplexityLimit(1000))
	server.SetRecoverFunc(func(context.Context, any) error {
		return &gqlerror.Error{Message: "internal server error", Extensions: map[string]any{"code": "INTERNAL"}}
	})
	server.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
		presented := gql.DefaultErrorPresenter(ctx, err)
		if presented.Extensions == nil {
			presented.Extensions = map[string]any{"code": "BAD_USER_INPUT"}
		} else if code, _ := presented.Extensions["code"].(string); code == "GRAPHQL_VALIDATION_FAILED" || code == "GRAPHQL_PARSE_FAILED" {
			presented.Extensions["code"] = "BAD_USER_INPUT"
		}
		return presented
	})
	bridged := adaptor.HTTPHandlerWithContext(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ctx, ok := adaptor.LocalContextFromHTTPRequest(r); ok {
			r = r.WithContext(ctx)
		}
		server.ServeHTTP(w, r)
	}))
	return func(c fiber.Ctx) error {
		if len(c.Body()) > maxBodyBytes {
			return fiber.ErrRequestEntityTooLarge
		}
		return bridged(c)
	}
}
