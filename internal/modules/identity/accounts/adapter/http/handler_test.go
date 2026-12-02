package http_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/refactorroom/go-fiber-e-commerce/internal/adapters/http/route"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	httpadapter "github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/adapter/http"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
)

// fakeUseCases is a stand-in inbound port; unimplemented methods panic if called.
type fakeUseCases struct {
	port.UseCases
	registered port.Registration
	calls      int
	err        error
}

func (f *fakeUseCases) Register(_ context.Context, in port.Registration) (domain.Account, error) {
	f.calls++
	f.registered = in
	return domain.Account{Email: in.Email, Password: "must-not-leak"}, f.err
}

func post(t *testing.T, uc port.UseCases, body string) (int, string) {
	t.Helper()
	app := fiber.New()
	route.Mount(app, httpadapter.New(uc).Routes()...)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(out)
}

func TestRegisterMapsJSONFieldsToCommand(t *testing.T) {
	uc := &fakeUseCases{}
	status, body := post(t, uc, `{"first_name":"Ada","last_name":"Lovelace","email":"ada@example.com",
		"username":"ada","password":"a long password","address":"1 Main St","phone_number":"555"}`)
	if status != http.StatusCreated {
		t.Fatalf("status = %d, body %s", status, body)
	}
	want := port.Registration{FirstName: "Ada", LastName: "Lovelace", Email: "ada@example.com",
		Username: "ada", Password: "a long password", Address: "1 Main St", PhoneNumber: "555"}
	if uc.registered != want {
		t.Fatalf("command = %+v, want %+v", uc.registered, want)
	}
	if strings.Contains(body, "must-not-leak") {
		t.Fatalf("response exposed password hash: %s", body)
	}
}

func TestRegisterRejectsMalformedJSONBeforeUseCase(t *testing.T) {
	uc := &fakeUseCases{}
	status, _ := post(t, uc, `{not json`)
	if status != http.StatusBadRequest || uc.calls != 0 {
		t.Fatalf("status = %d, calls = %d; want 400 and no use-case call", status, uc.calls)
	}
}

func TestRegisterTranslatesUseCaseErrors(t *testing.T) {
	uc := &fakeUseCases{err: commerce.ErrConflict}
	status, _ := post(t, uc, `{"email":"a@example.com"}`)
	if status != http.StatusConflict {
		t.Fatalf("status = %d, want 409", status)
	}
}
