// Package ports declares the shopping-cart module's inbound and outbound ports.
package port

import "errors"

var (
	ErrNotFound  = errors.New("cart not found")
	ErrNotActive = errors.New("cart is not active")
)
