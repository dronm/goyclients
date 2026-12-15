package goyclients

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func testClaims(body string) string {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	return enc(`{"alg":"RS256"}`) + "." + enc(body) + "." + enc("fake signature")
}
func testJWT(exp time.Time) string { return testClaims(fmt.Sprintf(`{"exp":%d}`, exp.Unix())) }

func jwtClient(t *testing.T, token string, h HTTPClient) *YClients {
	t.Helper()
	c, err := NewYClientsWithJWT(token, h)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestJWTExpiration(t *testing.T) {
	exp := time.Now().UTC().Truncate(time.Second).Add(time.Hour)
	token := testJWT(exp)
	c := jwtClient(t, token, contextDoer(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected HTTP"); return nil, nil }))
	for _, tc := range []struct {
		token string
		want  error
	}{
		{"", ErrInvalidToken}, {"bad.token.!", ErrInvalidToken}, {token + "\n", ErrInvalidToken},
		{token + ".more", ErrInvalidToken}, {testClaims("null"), ErrInvalidToken},
		{testClaims(`{"exp":"bad"}`), ErrInvalidToken}, {testClaims("{}"), ErrMissingExpiration},
		{testJWT(time.Now()), ErrTokenExpired},
	} {
		if _, err := NewYClientsWithJWT(tc.token, nil); !errors.Is(err, tc.want) {
			t.Fatalf("constructor %v", err)
		}
		if err := c.SetJWT(tc.token); !errors.Is(err, tc.want) {
			t.Fatalf("rotation %v", err)
		}
	}
	if got, err := c.TokenExpiresAt(); err != nil || got != exp {
		t.Fatal("failed rotation changed expiry")
	}
	if v, e := c.TokenExpired(); v || e != nil {
		t.Fatal("early expiry")
	}
	if v, e := c.TokenExpiresWithin(2 * time.Hour); !v || e != nil {
		t.Fatal("missing warning")
	}
	if v, e := c.TokenExpiresWithin(time.Minute); v || e != nil {
		t.Fatal("early warning")
	}
	if _, e := c.TokenExpiresWithin(-1); e == nil {
		t.Fatal("negative window")
	}
	old := time.Unix(100, 0).UTC()
	if got, e := DecodeJWTExpiration(testJWT(old)); e != nil || got != old {
		t.Fatal("offline decode")
	}
	// Simulate time passing after construction without sleeping.
	c.jwtStore().Store(&jwtCredential{testJWT(old), old})
	if v, e := c.TokenExpired(); !v || e != nil {
		t.Fatal("missed expiry")
	}
	if _, e := c.Accounts(7); !errors.Is(e, ErrTokenExpired) {
		t.Fatal(e)
	}
}

func TestLegacyAndMixedAuth(t *testing.T) {
	calls := 0
	h := contextDoer(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "api.yclients.com" {
			t.Fatal("legacy origin")
		}
		if r.URL.Path == authEndpoint {
			if r.Header.Get("Authorization") != "Bearer partner" {
				t.Fatal("login header")
			}
			return newMockResponse(201, `{"success":true,"data":{"user_token":"user"}}`), nil
		}
		if r.Header.Get("Authorization") != "Bearer partner, User user" {
			t.Fatal("legacy header")
		}
		return newMockResponse(401, ""), nil
	})
	c := NewYClients("partner", h)
	if err := c.Auth(&Auth{"login", "password"}); err != nil || c.User.UserToken != "user" {
		t.Fatal("legacy auth")
	}
	if _, err := c.StaffAll(7); err != ErrUnauthorized {
		t.Fatal(err)
	}
	token := testJWT(time.Now().Add(time.Hour))
	if c.SetJWT(token) != ErrAuthMode {
		t.Fatal("mode changed")
	}
	j := jwtClient(t, token, h)
	if j.Auth(&Auth{}) != ErrAuthMode || j.SendRequest(authEndpoint, "POST", nil, nil, nil, nil) != ErrAuthMode {
		t.Fatal("JWT login")
	}
	j.User.UserToken = "mixed"
	if _, err := j.StaffAll(7); err != ErrAuthMode || calls != 2 {
		t.Fatal("mixed credentials")
	}
}

func TestJWTOriginsAndGrants(t *testing.T) {
	partner, app := testJWT(time.Now().Add(time.Hour)), testJWT(time.Now().Add(2*time.Hour))
	h := contextDoer(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Host != "partner-api.yclients.ru" || r.Header.Get("Accept") != apiVersion {
			t.Fatal("wrong origin/version")
		}
		switch r.Header.Get("Authorization") {
		case "Bearer " + partner:
			if r.URL.Path != "/api/v1/companies" {
				return newMockResponse(403, ""), nil
			}
		case "Bearer " + app:
			if r.URL.Path == "/api/v1/accounts/8" {
				return newMockResponse(403, ""), nil
			}
		default:
			t.Fatal("unexpected credentials")
		}
		if r.URL.Path == "/api/v1/visits/1" {
			return newMockResponse(200, `{"success":true,"data":{}}`), nil
		}
		return newMockResponse(200, `{"success":true,"data":[]}`), nil
	})
	p, a := jwtClient(t, partner, h), jwtClient(t, app, h)
	if _, e := p.NewCompanyAPI().GetList(nil); e != nil {
		t.Fatal(e)
	}
	if _, e := p.Accounts(7); !errors.Is(e, ErrForbidden) {
		t.Fatal("partner grant")
	}
	if _, e := a.Accounts(8); !errors.Is(e, ErrForbidden) {
		t.Fatal("unconnected branch")
	}
	if _, e := a.Accounts(7); e != nil {
		t.Fatal(e)
	}
	if _, e := a.StaffAll(7); e != nil {
		t.Fatal(e)
	}
	if _, e := a.NewServiceAPI(7).Get(nil, &ServiceFilter{}); e != nil {
		t.Fatal(e)
	}
	if _, e := a.NewServiceCategoryAPI(7).GetByID(2); e != nil {
		t.Fatal(e)
	}
	if _, e := a.NewVisitAPI(7).GetByID(1); e != nil {
		t.Fatal(e)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+app {
			t.Error("custom origin auth")
		}
		fmt.Fprint(w, `{"success":true,"data":[]}`)
	}))
	defer server.Close()
	if _, err := NewYClientsWithJWTAndBaseURL(app, nil, "http://example.org"); err == nil {
		t.Fatal("insecure origin")
	}
	custom, err := NewYClientsWithJWTAndBaseURL(app, server.Client(), server.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = custom.StaffAll(7); err != nil {
		t.Fatal(err)
	}
}

func TestJWTConcurrency(t *testing.T) {
	a, b := testJWT(time.Now().Add(time.Hour)), testJWT(time.Now().Add(2*time.Hour))
	c := jwtClient(t, a, contextDoer(func(r *http.Request) (*http.Response, error) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+a && auth != "Bearer "+b {
			t.Error("torn credential")
		}
		return newMockResponse(200, `{"success":true,"data":[]}`), nil
	}))
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 150 {
				if i < 2 {
					if e := c.SetJWT([]string{a, b}[j%2]); e != nil {
						t.Error(e)
					}
				} else {
					if _, e := c.Accounts(7); e != nil {
						t.Error(e)
					}
					if _, e := c.TokenExpired(); e != nil {
						t.Error(e)
					}
				}
			}
		}()
	}
	wg.Wait()
	if e := c.SetJWT(b); e != nil || c.jwtStore().Load().raw != b {
		t.Fatal("replacement failed")
	}
}

func TestJWTRejections(t *testing.T) {
	token := testJWT(time.Now().Add(time.Hour))
	for _, tc := range []struct {
		status    int
		want      error
		challenge bool
	}{
		{401, ErrUnauthorized, false}, {401, ErrInvalidToken, true}, {403, ErrForbidden, false}, {429, ErrRateLimited, false}, {422, nil, false},
	} {
		calls := 0
		c := jwtClient(t, token, contextDoer(func(r *http.Request) (*http.Response, error) {
			calls++
			resp := newMockResponse(tc.status, token)
			if tc.challenge {
				resp.Header.Set("WWW-Authenticate", `Bearer error="invalid_token"`)
			}
			return resp, nil
		}))
		err := c.SendRequest("/api/v1/records/7", "POST", nil, nil, nil, nil)
		var api *APIError
		if calls != 1 || !errors.As(err, &api) || api.StatusCode != tc.status || tc.want != nil && !errors.Is(err, tc.want) || strings.Contains(err.Error(), token) || errors.Is(err, ErrInvalidToken) != tc.challenge {
			t.Fatal("incorrect rejection handling")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	c := jwtClient(t, token, contextDoer(func(r *http.Request) (*http.Response, error) {
		cancel()
		return nil, fmt.Errorf("%s: %w", token, r.Context().Err())
	}))
	if _, e := c.AccountsContext(ctx, 7); !errors.Is(e, context.Canceled) || strings.Contains(e.Error(), token) {
		t.Fatal("cancellation or redaction")
	}
	legacy := NewYClients("partner", contextDoer(func(*http.Request) (*http.Response, error) {
		return newMockResponse(200, `{"success":false,"meta":{"message":"password-secret"}}`), nil
	}))
	if e := legacy.Auth(&Auth{"user", "password-secret"}); e == nil || strings.Contains(e.Error(), "password-secret") {
		t.Fatal("password leak")
	}
}

func TestJWTReplacementPayment(t *testing.T) {
	a, b := testJWT(time.Now().Add(time.Hour)), testJWT(time.Now().Add(2*time.Hour))
	calls := 0
	h := contextDoer(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Header.Get("Authorization") != "Bearer "+b || req.URL.Path != "/api/v1/company/7/sale/22/payment" {
			t.Fatal("incorrect payment authorization")
		}
		if calls == 1 {
			r := newMockResponse(403, "")
			r.Header.Set("WWW-Authenticate", `Bearer realm="api", error="insufficient_scope"`)
			return r, nil
		}
		return newMockResponse(200, saleTestResponse), nil
	})
	if _, err := NewYClients(a, h).StaffAll(7); err != ErrAuthMode {
		t.Fatal("JWT on legacy host")
	}
	c := jwtClient(t, a, h)
	sale := c.NewSaleAPI(7)
	if err := c.SetJWT(b); err != nil {
		t.Fatal(err)
	}
	payment := AccountPayment{AccountID: 44, AmountKopecks: 1}
	if _, err := sale.Pay(22, payment); !errors.Is(err, ErrInsufficientScope) || !errors.Is(err, ErrForbidden) || calls != 1 {
		t.Fatal("scope handling")
	}
}
