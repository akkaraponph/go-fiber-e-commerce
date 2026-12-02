package configs

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

type FiberHttpServiceParams struct {
	Port    string
	Address string
}

func NewFiberHttpServiceParams() *FiberHttpServiceParams {

	fmt.Println("Port = ", SERVER_HTTP_PORT)

	return &FiberHttpServiceParams{
		Port:    SERVER_HTTP_PORT,
		Address: "",
	}
}

func NewFiberHTTPService(params *FiberHttpServiceParams) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit: 200 * 1024 * 1024,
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
