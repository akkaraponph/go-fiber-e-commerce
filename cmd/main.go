package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/app"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/database"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/pkg/configs"
	"github.com/spf13/viper"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	params := configs.NewFiberHttpServiceParams()
	server := configs.NewFiberHTTPService(params)
	db, err := database.NewDatabase()
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	if configs.DEV_AUTH && configs.APP_ENV != "development" {
		return errors.New("DEV_AUTH requires APP_ENV=development")
	}
	identity, err := accounts.New(db, accounts.Options{
		DevAuth:        configs.DEV_AUTH,
		GoogleClientID: viper.GetString("GOOGLE_CLIENT_ID"), GoogleSecret: viper.GetString("GOOGLE_CLIENT_SECRET"),
		GoogleRedirect: viper.GetString("GOOGLE_REDIRECT_URI"), OAuthTokenKey: viper.GetString("OAUTH_TOKEN_KEY"),
		SMTPAddress: viper.GetString("SMTP_ADDRESS"), MailFrom: viper.GetString("MAIL_FROM"),
	})
	if err != nil {
		return err
	}
	if configs.DB_RUN_SEEDER || viper.GetString("BOOTSTRAP_ADMIN_EMAIL") != "" {
		err = identity.Service.BootstrapAdmin(ctx, ports.Registration{
			Email: viper.GetString("BOOTSTRAP_ADMIN_EMAIL"), Username: viper.GetString("BOOTSTRAP_ADMIN_USERNAME"),
			Password: viper.GetString("BOOTSTRAP_ADMIN_PASSWORD"),
		})
		if err != nil {
			return err
		}
	}
	app.Register(server, db, identity)
	workerCtx, stopWorker := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		identity.RunMailWorker(workerCtx)
	}()
	defer func() { stopWorker(); <-done }()
	return server.Listen(":"+params.Port, fiber.ListenConfig{GracefulContext: ctx, ShutdownTimeout: 10 * time.Second})
}
