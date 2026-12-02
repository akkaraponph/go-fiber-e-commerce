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
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/pgstore"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/transactors"
	"github.com/refactorroom/go-fiber-e-commerce/internal/core/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/adapters/credentials"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/adapters/google"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/adapters/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/adapters/persistence"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/adapters/smtp"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/application/ports"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/accounts/application/service"
	"gorm.io/gorm"
)

type Options struct {
	DevAuth                                                     bool
	GoogleClientID, GoogleSecret, GoogleRedirect, OAuthTokenKey string
	SMTPAddress, MailFrom                                       string
}

type Module struct {
	Service *service.Accounts
	options Options
}

func New(db *gorm.DB, o Options) (*Module, error) {
	store := pgstore.Store{DB: db}
	var gateway ports.OAuthGateway
	var tokens ports.OAuthRepository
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
		tokens = persistence.OAuth{Store: store, Key: key, ClientID: o.GoogleClientID}
	}
	if o.SMTPAddress != "" {
		_, _, addrErr := net.SplitHostPort(o.SMTPAddress)
		from, err := mail.ParseAddress(o.MailFrom)
		if addrErr != nil || err != nil || from.Address != o.MailFrom {
			return nil, errors.New("SMTP_ADDRESS requires a host:port and a valid MAIL_FROM")
		}
	}
	return &Module{Service: service.New(persistence.Repository{Store: store}, credentials.Argon2{},
		transactors.NewTransactorRepo(db), commerce.NewAuditRecorder(store), gateway, tokens), options: o}, nil
}

func (m *Module) Register(r fiber.Router) {
	r.Use(httpadapter.Authenticate(m.Service, m.options.DevAuth))
	httpadapter.Register(r, m.Service)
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
