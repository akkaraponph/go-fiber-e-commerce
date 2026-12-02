package google

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/port"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/refactorroom/go-fiber-e-commerce/internal/application/domain/commerce"
	"github.com/refactorroom/go-fiber-e-commerce/internal/modules/identity/accounts/domain"
)

// Gateway is the Google OpenID Connect authorization-code adapter.
type Gateway struct {
	ClientID, ClientSecret, RedirectURI string
	Client                              *http.Client
}

func (g Gateway) AuthorizationURL(state, verifier string) string {
	challenge := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"client_id": {g.ClientID}, "redirect_uri": {g.RedirectURI}, "response_type": {"code"}, "scope": {"openid profile"},
		"state": {state}, "access_type": {"offline"}, "code_challenge_method": {"S256"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])},
	}
	return "https://accounts.google.com/o/oauth2/v2/auth?" + q.Encode()
}

func (g Gateway) Exchange(ctx context.Context, code, verifier string) (domain.OAuthTokens, error) {
	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
	}
	form := url.Values{"client_id": {g.ClientID}, "client_secret": {g.ClientSecret}, "redirect_uri": {g.RedirectURI},
		"grant_type": {"authorization_code"}, "code": {code}, "code_verifier": {verifier}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	if err != nil {
		return domain.OAuthTokens{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := g.decode(req, &tok); err != nil {
		return domain.OAuthTokens{}, err
	}
	if tok.AccessToken == "" || !strings.EqualFold(tok.TokenType, "Bearer") {
		return domain.OAuthTokens{}, commerce.ErrUnauthorized
	}
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	if err != nil {
		return domain.OAuthTokens{}, err
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	var info struct {
		Subject string `json:"sub"`
	}
	if err := g.decode(req, &info); err != nil {
		return domain.OAuthTokens{}, err
	}
	if info.Subject == "" {
		return domain.OAuthTokens{}, commerce.ErrUnauthorized
	}
	return domain.OAuthTokens{Subject: info.Subject, AccessToken: tok.AccessToken, RefreshToken: tok.RefreshToken, TokenType: tok.TokenType, ExpiresIn: tok.ExpiresIn}, nil
}

func (g Gateway) decode(req *http.Request, out any) error {
	res, err := g.Client.Do(req)
	if err != nil {
		return commerce.ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode >= 500 {
		return commerce.ErrUnavailable
	}
	if res.StatusCode != http.StatusOK {
		return commerce.ErrUnauthorized
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out); err != nil {
		return commerce.ErrUnavailable
	}
	return nil
}

var _ port.OAuthGateway = Gateway{}
