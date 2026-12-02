// Package eventbus provides synchronous, in-process event dispatch.
// Payloads are shared with handlers and should be treated as read-only.
// Delivery is not durable and has no transaction or post-commit guarantee.
package eventbus
