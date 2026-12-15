// Package goyclients implements integration with yclients.com
package goyclients

// https://developers.yclients.com/ru/#section/SDK

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var (
	APIEndpoint = "https://api.yclients.com" ///api/v1
	// Deprecated: request logging is disabled to protect credentials.
	IsDebug bool
)

const (
	apiVersion         = "application/vnd.yclients.v2+json"
	apiVersionEndpoint = "/api/v1"
	defHTTPTimeout     = 10
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

type RespError struct {
	Message string `json:"message"`
}

type Response struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Meta    json.RawMessage `json:"meta"`
}

type YClients struct {
	PartnerToken string
	User         User
	HTTPClient   HTTPClient
}

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

func NewYClients(partnerToken string, httpClient HTTPClient) *YClients {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defHTTPTimeout * time.Second}
	}
	return &YClients{
		PartnerToken: partnerToken,
		HTTPClient:   httpClient,
	}
}

func (c *YClients) SendRequest(cmdEndpoint string, rMethod string, urlParams url.Values, jsnParams, data, meta any) error {
	return c.sendContext(context.Background(), cmdEndpoint, rMethod, urlParams, jsnParams, data, meta, requestMode{classic: true})
}

// Keep the exported YClients layout compatible with existing struct literals.
type originClient struct {
	HTTPClient
	origin string
	jwt    *atomic.Pointer[jwtCredential]
}

func (c *YClients) endpoint() string {
	if h, ok := c.HTTPClient.(*originClient); ok {
		return h.origin
	}
	return APIEndpoint
}

// NewYClientsWithBaseURL accepts a trusted HTTPS origin without a path.
func NewYClientsWithBaseURL(token string, client HTTPClient, origin string) (*YClients, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(origin, "?#%") || (u.Path != "" && u.Path != "/") || strings.HasSuffix(u.Host, ":") {
		return nil, errors.New("invalid YClients HTTPS origin")
	}
	if port := u.Port(); port != "" {
		n, e := strconv.ParseUint(port, 10, 16)
		if e != nil || n == 0 {
			return nil, errors.New("invalid YClients port")
		}
	}
	c := NewYClients(token, client)
	if standard, ok := c.HTTPClient.(*http.Client); ok {
		copy := *standard
		copy.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		c.HTTPClient = &copy
	}
	c.HTTPClient = &originClient{HTTPClient: c.HTTPClient, origin: "https://" + u.Host}
	return c, nil
}
