// Package routers holds the shared-kernel route tables. They name paths and middleware, never logic.
package routers

import (
	"context"

	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/handlers"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
)

// Health is GET /health.
func Health(ping func(context.Context) error) route.Group {
	return route.Group{Routes: []route.Route{{Method: "GET", Path: "/health", Handler: handlers.Health(ping)}}}
}
