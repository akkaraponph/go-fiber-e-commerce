// Package server builds the Fiber application and renders REST errors.
package server

import (
	"errors"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/refactorroom/go-fiber-e-commerce/pkg/configs"
)

// Params are the listener settings.
type Params struct {
	Port    string
	Address string
}

// NewParams reads the listener settings from configuration.
func NewParams() *Params {

	fmt.Println("Port = ", configs.SERVER_HTTP_PORT)

	return &Params{
		Port:    configs.SERVER_HTTP_PORT,
		Address: "",
	}
}

// New returns the Fiber app with the shared error handler, request logging and CORS.
func New(params *Params) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit:    1024 * 1024,
		ErrorHandler: ErrorHandler,
	})
	app.Use(logger.New())
	// storageservice.NewS3Client(configs.S3REGION)
	// app.Use(requestid.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{
			fiber.MethodGet,
			fiber.MethodPost,
			fiber.MethodHead,
			fiber.MethodPut,
			fiber.MethodDelete,
			fiber.MethodPatch,
		},
		AllowHeaders: []string{"*"},
	}))

	log.Printf("Starting Fiber HTTP listener at Port [%s]...", params.Port)

	return app
}

// ErrorHandler renders every error as {"error":{"code":<status>,"message":...}}.
// Only *fiber.Error messages are exposed; any other error becomes a generic 500
// so internals do not leak.
func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	msg := "internal server error"
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code, msg = fe.Code, fe.Message
	} else {
		log.Printf("unhandled error: %v", err)
	}
	return c.Status(code).JSON(fiber.Map{"error": fiber.Map{"code": code, "message": msg}})
}
