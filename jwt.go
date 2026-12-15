package goyclients

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"path"
	"strings"
	"sync/atomic"
	"time"
)

const JWTAPIEndpoint = "https://partner-api.yclients.ru"

var (
	ErrAuthMode          = errors.New("incompatible YClients authentication mode")
	ErrInvalidToken      = errors.New("invalid YClients token")
	ErrMissingExpiration = errors.New("missing YClients JWT expiration")
	ErrTokenExpired      = errors.New("expired YClients JWT")
	ErrInsufficientScope = errors.New("insufficient YClients scope")
	ErrRateLimited       = errors.New("YClients rate limit exceeded")
)

// Each request reads a single immutable snapshot, including its expiration.
type jwtCredential struct {
	raw     string
	expires time.Time
}

// NewYClientsWithJWT accepts a partner JWT for public methods or an application
// JWT for branch permissions. YClients determines the grants on each request.
func NewYClientsWithJWT(token string, client HTTPClient) (*YClients, error) {
	return NewYClientsWithJWTAndBaseURL(token, client, JWTAPIEndpoint)
}

// NewYClientsWithJWTAndBaseURL requires a trusted HTTPS origin.
func NewYClientsWithJWTAndBaseURL(token string, client HTTPClient, origin string) (*YClients, error) {
	c, err := NewYClientsWithBaseURL("", client, origin)
	if err != nil {
		return nil, err
	}
	c.HTTPClient.(*originClient).jwt = new(atomic.Pointer[jwtCredential])
	if err = c.SetJWT(token); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *YClients) jwtStore() *atomic.Pointer[jwtCredential] {
	if c != nil {
		if h, ok := c.HTTPClient.(*originClient); ok {
			return h.jwt
		}
	}
	return nil
}

// DecodeJWTExpiration reads exp without verifying the signature or any grants.
// It also accepts expired credentials for offline inspection.
func DecodeJWTExpiration(token string) (time.Time, error) {
	var zero time.Time
	parts := strings.SplitN(token, ".", 4)
	if len(parts) != 3 || strings.ContainsAny(token, "\r\n") {
		return zero, ErrInvalidToken
	}
	var decoded [3][]byte
	for i, s := range parts {
		b, err := base64.RawURLEncoding.DecodeString(s)
		if err != nil || len(b) == 0 {
			return zero, ErrInvalidToken
		}
		decoded[i] = b
	}
	var header struct {
		Alg string `json:"alg"`
	}
	var claims *struct {
		Exp *int64 `json:"exp"`
	}
	if json.Unmarshal(decoded[0], &header) != nil || strings.TrimSpace(header.Alg) == "" || strings.EqualFold(header.Alg, "none") {
		return zero, ErrInvalidToken
	}
	if json.Unmarshal(decoded[1], &claims) != nil || claims == nil {
		return zero, ErrInvalidToken
	}
	if claims.Exp == nil {
		return zero, ErrMissingExpiration
	}
	// Limit NumericDate to years 0001 through 9999.
	if *claims.Exp < -62135596800 || *claims.Exp > 253402300799 {
		return zero, ErrInvalidToken
	}
	return time.Unix(*claims.Exp, 0).UTC(), nil
}

// SetJWT atomically installs an already issued token. It makes no API calls,
// persists nothing and leaves the old token intact on failure.
func (c *YClients) SetJWT(token string) error {
	store := c.jwtStore()
	if store == nil {
		return ErrAuthMode
	}
	exp, err := DecodeJWTExpiration(token)
	if err != nil {
		return err
	}
	if !time.Now().Before(exp) {
		return ErrTokenExpired
	}
	store.Store(&jwtCredential{raw: token, expires: exp})
	return nil
}

// TokenExpiresAt returns the unverified expiration in UTC.
func (c *YClients) TokenExpiresAt() (time.Time, error) {
	store := c.jwtStore()
	if store == nil {
		return time.Time{}, ErrAuthMode
	}
	return store.Load().expires, nil
}

func (c *YClients) TokenExpired() (bool, error) { return c.TokenExpiresWithin(0) }

// TokenExpiresWithin includes already expired credentials.
func (c *YClients) TokenExpiresWithin(d time.Duration) (bool, error) {
	if d < 0 {
		return false, errors.New("negative YClients expiration window")
	}
	exp, err := c.TokenExpiresAt()
	return err == nil && !time.Now().Add(d).Before(exp), err
}

func (c *YClients) authorize(req *http.Request, online bool) error {
	login := path.Clean(req.URL.Path) == authEndpoint
	if store := c.jwtStore(); store != nil {
		if login || c.PartnerToken != "" || c.User.UserToken != "" {
			return ErrAuthMode
		}
		token := store.Load()
		if !time.Now().Before(token.expires) {
			return ErrTokenExpired
		}
		req.Header.Set("Authorization", "Bearer "+token.raw)
		return nil
	}
	// Refuse a JWT passed to a legacy constructor before sending it to the old host.
	if strings.Count(c.PartnerToken, ".") == 2 {
		if _, err := DecodeJWTExpiration(c.PartnerToken); err == nil || err == ErrMissingExpiration {
			return ErrAuthMode
		}
	}
	if strings.ContainsAny(c.PartnerToken+c.User.UserToken, "\r\n") {
		return ErrAuthMode
	}
	auth := "Bearer " + c.PartnerToken
	if !online && !login && c.User.UserToken != "" {
		auth += ", User " + c.User.UserToken
	}
	req.Header.Set("Authorization", auth)
	return nil
}
