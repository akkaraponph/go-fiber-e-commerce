package google

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestAuthorizationAndTokenExchange(t *testing.T) {
	g := Gateway{ClientID: "example-client", ClientSecret: "example-secret", RedirectURI: "http://localhost:8081/callback"}
	u, err := url.Parse(g.AuthorizationURL("one-time-state", "secret-verifier"))
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "accounts.google.com" || u.Query().Get("state") != "one-time-state" ||
		u.Query().Get("code_challenge_method") != "S256" || u.Query().Get("code_challenge") == "" ||
		u.Query().Get("code_challenge") == "secret-verifier" {
		t.Fatalf("authorization URL is missing expected fields: %s", u)
	}
	g.Client = &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.String() {
		case "https://oauth2.googleapis.com/token":
			if err := req.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if req.Method != "POST" || req.Form.Get("grant_type") != "authorization_code" ||
				req.Form.Get("code_verifier") != "secret-verifier" || req.Form.Get("code") != "provider-code" {
				t.Fatalf("token request: %s %v", req.Method, req.Form)
			}
			body = `{"access_token":"provider-access","refresh_token":"provider-refresh","token_type":"Bearer","expires_in":3600}`
		case "https://openidconnect.googleapis.com/v1/userinfo":
			if req.Header.Get("Authorization") != "Bearer provider-access" {
				t.Fatal("missing upstream bearer token")
			}
			body = `{"sub":"stable-provider-subject"}`
		default:
			t.Fatalf("unexpected upstream URL %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	out, err := g.Exchange(context.Background(), "provider-code", "secret-verifier")
	if err != nil || out.Subject != "stable-provider-subject" || out.RefreshToken != "provider-refresh" || out.ExpiresIn != 3600 {
		t.Fatalf("exchange failed: %v %+v", err, out)
	}
}
