package accounts

import (
	"context"
	"encoding/base64"
	"errors"
	"log"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	commerceports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/adapter/credentials"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/adapter/google"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/adapter/repository"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/adapter/repository/models"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/adapter/smtp"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/application"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/database/postgres"
	"gorm.io/gorm"
)

type Options struct {
	DevAuth                                                     bool
	GoogleClientID, GoogleSecret, GoogleRedirect, OAuthTokenKey string
	SMTPAddress, MailFrom                                       string
}

type Module struct {
	Service port.UseCases
	options Options
}

func New(store postgres.Store, tx commerceports.Transactor, audit commerceports.Auditor, o Options) (*Module, error) {
	var gateway port.OAuthGateway
	var tokens port.OAuthRepository
	if o.GoogleClientID != "" || o.GoogleSecret != "" || o.GoogleRedirect != "" || o.OAuthTokenKey != "" {
		key, err := base64.StdEncoding.DecodeString(o.OAuthTokenKey)
		redirect, urlErr := url.Parse(o.GoogleRedirect)
		if err != nil || len(key) != 32 || o.GoogleClientID == "" || o.GoogleSecret == "" || urlErr != nil ||
			redirect.Hostname() == "" || redirect.Fragment != "" || redirect.User != nil ||
			(redirect.Scheme != "https" && !(redirect.Scheme == "http" && (redirect.Hostname() == "localhost" || redirect.Hostname() == "127.0.0.1"))) {
			return nil, errors.New("invalid Google OAuth configuration")
		}
		client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		gateway = google.Gateway{ClientID: o.GoogleClientID, ClientSecret: o.GoogleSecret, RedirectURI: o.GoogleRedirect, Client: client}
		tokens = repository.OAuth{Store: store, Tx: tx, Key: key, ClientID: o.GoogleClientID}
	}
	if o.SMTPAddress != "" {
		_, _, addrErr := net.SplitHostPort(o.SMTPAddress)
		from, err := mail.ParseAddress(o.MailFrom)
		if addrErr != nil || err != nil || from.Address != o.MailFrom {
			return nil, errors.New("SMTP_ADDRESS requires a host:port and a valid MAIL_FROM")
		}
	}
	return &Module{Service: application.NewAccountService(repository.AccountRepository{Store: store}, credentials.Argon2{},
		tx, audit, gateway, tokens), options: o}, nil
}

func (m *Module) Register(r fiber.Router) {
	r.Use(httpadapter.Authenticate(m.Service, m.options.DevAuth))
	route.Mount(r, httpadapter.New(m.Service).Routes()...)
}

func (m *Module) RunMailWorker(ctx context.Context) {
	if m.options.SMTPAddress == "" {
		return
	}
	mailer := smtp.Mailer{Address: m.options.SMTPAddress, From: m.options.MailFrom}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for i := 0; i < 20 && ctx.Err() == nil; i++ {
				processed, err := m.Service.DeliverOne(ctx, mailer)
				if err != nil {
					log.Printf("mail worker: %v", err)
				}
				if !processed || err != nil {
					break
				}
			}
		}
	}
}

// Migrate creates the users table owned by this module.
func Migrate(tx *gorm.DB) error { return tx.AutoMigrate(&models.UserModel{}) }
