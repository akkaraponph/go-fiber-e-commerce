package app_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
)

func TestAuditRecorderAcrossModules(t *testing.T) {
	_, _, anon := setup(t)
	admin := client{app: anon.app, token: login(t, anon, "admin").AccessToken}
	adminAccount := response[struct{ ID uuid.UUID }](t, admin, "GET", "/v1/me", nil, 200)
	buyer, _ := createUser(t, anon, "buyer")
	category := response[struct{ ID uuid.UUID }](t, admin, "POST", "/v1/categories", requestData{"name": "Bags"}, 201)
	response[requestData](t, admin, "PUT", "/v1/admin/users/"+buyer.ID.String()+"/role", requestData{"role_id": "seller"}, 204)

	audits := response[[]commerce.AuditEntry](t, admin, "GET", "/v1/admin/audit", nil, 200)
	for _, want := range []commerce.AuditEvent{
		{EntityType: "category", EntityID: category.ID, Action: "create", UserID: adminAccount.ID},
		{EntityType: "user", EntityID: buyer.ID, Action: "assign_role", UserID: adminAccount.ID, Description: "seller"},
	} {
		matches := 0
		for _, entry := range audits {
			event := entry.AuditEvent
			if event.EntityType != want.EntityType || event.EntityID != want.EntityID {
				continue
			}
			if event.ID == uuid.Nil || entry.Timestamp.IsZero() {
				t.Fatalf("missing PostgreSQL audit defaults: %+v", entry)
			}
			event.ID = uuid.Nil
			if event != want {
				t.Fatalf("event = %+v, want %+v", event, want)
			}
			matches++
		}
		if matches != 1 {
			t.Fatalf("found %d entries for %s %s, want one", matches, want.EntityType, want.EntityID)
		}
	}
}
