package accounts

import (
	"encoding/base64"
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/accounts/credentials"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/adapters/accounts/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/accounts/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	accountsports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/accounts"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	accountsservice "github.com/refactorroom/go-fiber-e-commerce/internal/application/services/accounts"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"gorm.io/gorm"
)

// Options contains the secret used to sign access tokens. JWT_SIGNING_KEY must be
// base64-encoded key material containing exactly 32 bytes.
type Options struct {
	JWTSigningKey string
}

type Module struct {
	Service accountsports.UseCases
}

func New(store postgres.Store, tx commerceports.Transactor, audit commerceports.Auditor, o Options) (*Module, error) {
	key, err := base64.StdEncoding.DecodeString(o.JWTSigningKey)
	if err != nil || len(key) != 32 {
		return nil, errors.New("JWT_SIGNING_KEY must be base64-encoded 32-byte key material")
	}
	return &Module{Service: accountsservice.NewAccountService(repository.AccountRepository{Store: store},
		credentials.Argon2{}, tx, audit, key)}, nil
}

func (m *Module) Register(r fiber.Router) {
	r.Use(httpadapter.Authenticate(m.Service))
	route.Mount(r, httpadapter.New(m.Service).Routes()...)
}

// Migrate creates the users table owned by this module.
func Migrate(tx *gorm.DB) error { return tx.AutoMigrate(&models.UserModel{}) }
