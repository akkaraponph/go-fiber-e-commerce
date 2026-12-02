package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/app"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/server"
	accountsports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/tasks/riverqueue"
	"github.com/refactorroom/go-fiber-e-commerce/pkg/configs"
	"github.com/spf13/viper"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	params := server.NewParams()
	serv := server.New(params)
	db, err := database.NewDatabase(app.Migrations()...)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	infra := app.NewInfra(db)
	identity, err := accounts.New(infra.Store, infra.Transactor, infra.Audit, accounts.Options{
		JWTSigningKey: viper.GetString("JWT_SIGNING_KEY"),
	})
	if err != nil {
		return err
	}
	if configs.DB_RUN_SEEDER || viper.GetString("BOOTSTRAP_ADMIN_EMAIL") != "" {
		err = identity.Service.BootstrapAdmin(ctx, accountsports.Registration{
			Email: viper.GetString("BOOTSTRAP_ADMIN_EMAIL"), Username: viper.GetString("BOOTSTRAP_ADMIN_USERNAME"),
			Password: viper.GetString("BOOTSTRAP_ADMIN_PASSWORD"),
		})
		if err != nil {
			return err
		}
	}
	app.Register(serv, infra, identity)
	pool, err := pgxpool.New(ctx, configs.DB_URL)
	if err != nil {
		return fmt.Errorf("river pool: %w", err)
	}
	defer pool.Close()
	jobs, err := riverqueue.New(pool, infra.Store)
	if err != nil {
		return err
	}
	// River treats cancelling Start's context as a hard stop, so SIGTERM must not reach it;
	// Shutdown drains running jobs after the HTTP server has stopped.
	if err := jobs.Start(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("river start: %w", err)
	}
	defer func() {
		if stopErr := jobs.Shutdown(30*time.Second, 10*time.Second); stopErr != nil {
			err = errors.Join(err, fmt.Errorf("river shutdown: %w", stopErr))
		}
	}()
	return serv.Listen(":"+params.Port, fiber.ListenConfig{GracefulContext: ctx, ShutdownTimeout: 10 * time.Second})
}
