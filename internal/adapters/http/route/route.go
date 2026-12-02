// Package route is the routing contract of the REST adapters: a route table is plain data that Mount
// registers on a Fiber router. It keeps "which method and path reach which handler" apart from the
// handlers themselves.
package route

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/gofiber/fiber/v3"
)

// Route maps one method and path to a handler.
type Route struct {
	Method     string          // GET, POST, PUT or DELETE
	Path       string          // written literally, relative to the group; "/" stays "/"
	Middleware []fiber.Handler // run in order before Handler, after the group's middleware
	Handler    fiber.Handler
}

// Group is a set of routes under one prefix that share middleware.
type Group struct {
	Prefix     string          // "" registers on the parent router
	Middleware []fiber.Handler // applied through the Fiber group, so it also covers unmatched paths below Prefix
	Routes     []Route         // registration order is significant
}

var methods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete}

// Mount registers groups, and the routes inside each, in the order given. It panics at startup when a
// route table is malformed, so a bad table stops the process before it listens.
func Mount(r fiber.Router, groups ...Group) {
	for _, g := range groups {
		if g.Prefix == "" && len(g.Middleware) > 0 {
			panic("route: group with middleware needs a prefix")
		}
		target := r
		if g.Prefix != "" {
			target = r.Group(g.Prefix, toAny(g.Middleware)...)
		}
		for _, rt := range g.Routes {
			where := fmt.Sprintf("route %s %s%s", rt.Method, g.Prefix, rt.Path)
			if !slices.Contains(methods, rt.Method) {
				panic("route: unsupported method for " + where)
			}
			if rt.Handler == nil {
				panic("route: nil handler for " + where)
			}
			chain := append(slices.Clone(rt.Middleware), rt.Handler)
			target.Add([]string{rt.Method}, rt.Path, chain[0], toAny(chain[1:])...)
		}
	}
}

func toAny(hs []fiber.Handler) []any {
	out := make([]any, len(hs))
	for i, h := range hs {
		out[i] = h
	}
	return out
}
