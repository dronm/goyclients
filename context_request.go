package goyclients

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const maxContextResponseBytes int64 = 8 * 1024 * 1024

// APIError means YClients explicitly rejected a request. Its status remains
// available to callers, while Is preserves the existing authorization errors.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e == nil {
		return "YClients API error"
	}
	return fmt.Sprintf("YClients API rejected request (HTTP %d): %s", e.StatusCode, e.Message)
}

func (e *APIError) Is(target error) bool {
	return e != nil && (e.StatusCode == http.StatusUnauthorized && target == ErrUnauthorized ||
		e.StatusCode == http.StatusForbidden && target == ErrForbidden ||
		e.StatusCode == http.StatusTooManyRequests && target == ErrRateLimited)
}

// OutcomeUnknownError means a mutating request may have reached YClients. It is
// not permission to repeat the operation; reconcile the original payment first.
type OutcomeUnknownError struct {
	Cause error
}

func (e *OutcomeUnknownError) Error() string {
	return "YClients request outcome is unknown; reconcile the original operation before retrying"
}

func (e *OutcomeUnknownError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func IsOutcomeUnknown(err error) bool {
	var unknown *OutcomeUnknownError
	return errors.As(err, &unknown)
}

type contextRequestError struct {
	message string
	cause   error
}

func (e *contextRequestError) Error() string { return e.message }
func (e *contextRequestError) Unwrap() error { return e.cause }

func contextResponseFailure(mutating bool, message string, cause error) error {
	wrapped := &contextRequestError{message: message, cause: cause}
	if mutating {
		return &OutcomeUnknownError{Cause: wrapped}
	}
	return wrapped
}

// SendRequestContext is the additive, cancellable transport for financial
// operations. It never retries a request, never logs bodies or credentials, and
// conservatively identifies ambiguous writes.
func (c *YClients) SendRequestContext(ctx context.Context, cmdEndpoint, rMethod string, urlParams url.Values, jsnParams, data, meta any) error {
	return c.sendContext(ctx, cmdEndpoint, rMethod, urlParams, jsnParams, data, meta, requestMode{})
}

type requestMode struct {
	online, readOnly, cancel bool
	classic                  bool // SendRequest permits large responses and explicit null data.
	info                     *ResponseInfo
}

type ResponseInfo struct {
	StatusCode int
	RetryAfter string
	Meta       json.RawMessage
}

func (c *YClients) sendContext(ctx context.Context, cmdEndpoint, rMethod string, urlParams url.Values, jsnParams, data, meta any, mode requestMode) error {
	if ctx == nil {
		return errors.New("YClients request context is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if c == nil || c.HTTPClient == nil {
		return errors.New("YClients HTTP client is not initialized")
	}
	var body io.Reader
	if jsnParams != nil {
		encoded, err := json.Marshal(jsnParams)
		if err != nil {
			return &contextRequestError{message: "cannot encode YClients request", cause: err}
		}
		body = bytes.NewReader(encoded)
	}
	endpoint, err := url.Parse(strings.TrimRight(c.endpoint(), "/") + "/" + strings.TrimLeft(cmdEndpoint, "/"))
	if err != nil || endpoint == nil || endpoint.Host == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.User != nil || endpoint.Fragment != "" {
		return errors.New("invalid YClients endpoint configuration")
	}
	query := endpoint.Query()
	for key, values := range urlParams {
		for _, value := range values {
			query.Add(key, value)
		}
	}
	endpoint.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, rMethod, endpoint.String(), body)
	if err != nil {
		return errors.New("cannot construct YClients request")
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", apiVersion)
	if err := c.authorize(request, mode.online); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	client := c.HTTPClient
	if standard, ok := client.(*http.Client); ok {
		// Avoid a redirect changing POST to GET or forwarding credentials to a
		// different origin. Copy rather than mutate the caller's shared client.
		copy := *standard
		copy.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		client = &copy
	}
	mutating := !mode.readOnly && rMethod != http.MethodGet && rMethod != http.MethodHead && rMethod != http.MethodOptions
	response, err := client.Do(request)
	if mode.info != nil && response != nil {
		mode.info.StatusCode = response.StatusCode
		mode.info.RetryAfter = response.Header.Get("Retry-After")
	}
	if err != nil {
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		return contextResponseFailure(mutating, "YClients request failed", err)
	}
	if response == nil {
		return contextResponseFailure(mutating, "YClients response is missing", nil)
	}
	if response.Body != nil {
		defer response.Body.Close()
	}
	// Explicit client errors are definite rejections, including authentication
	// failures whose response bodies were replaced by a proxy. 408 is uncertain.
	definiteClientError := response.StatusCode >= 400 && response.StatusCode < 500 && response.StatusCode != http.StatusRequestTimeout
	if response.StatusCode >= 500 || response.StatusCode == http.StatusRequestTimeout {
		cause := &APIError{StatusCode: response.StatusCode, Message: "server did not confirm the operation"}
		return contextResponseFailure(mutating, "YClients server did not confirm the operation", cause)
	}
	if definiteClientError {
		// Preserve direct sentinel comparisons in existing SendRequest clients.
		if mode.classic && c.jwtStore() == nil {
			switch response.StatusCode {
			case http.StatusUnauthorized:
				return ErrUnauthorized
			case http.StatusForbidden:
				return ErrForbidden
			}
		}
		rejection := &APIError{StatusCode: response.StatusCode, Message: "request rejected"}
		if c.jwtStore() != nil {
			switch {
			case response.StatusCode == http.StatusUnauthorized && bearerError(response.Header, "invalid_token"):
				return errors.Join(ErrInvalidToken, rejection)
			case response.StatusCode == http.StatusForbidden && bearerError(response.Header, "insufficient_scope"):
				return errors.Join(ErrInsufficientScope, rejection)
			}
		}
		return rejection
	}
	if mode.cancel && response.StatusCode == http.StatusNoContent {
		return nil
	}
	if mode.info != nil && mutating && response.StatusCode != 200 && response.StatusCode != 201 {
		return contextResponseFailure(true, "unconfirmed YClients status", nil)
	}
	if response.Body == nil {
		return contextResponseFailure(mutating, "YClients response body is missing", nil)
	}
	var reader io.Reader = response.Body
	if !mode.classic {
		reader = io.LimitReader(reader, maxContextResponseBytes+1)
	}
	encoded, err := io.ReadAll(reader)
	if err != nil {
		return contextResponseFailure(mutating, "cannot read YClients response", err)
	}
	if !mode.classic && int64(len(encoded)) > maxContextResponseBytes {
		return contextResponseFailure(mutating, "YClients response exceeds the supported size", nil)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return contextResponseFailure(mutating, "unexpected YClients HTTP status", &APIError{StatusCode: response.StatusCode, Message: "unexpected HTTP status"})
	}
	var envelope struct {
		Success *bool           `json:"success"`
		Data    json.RawMessage `json:"data"`
		Meta    json.RawMessage `json:"meta"`
	}
	if err = json.Unmarshal(encoded, &envelope); err != nil || envelope.Success == nil {
		return contextResponseFailure(mutating, "invalid YClients response envelope", err)
	}
	if !*envelope.Success {
		var details map[string]json.RawMessage
		if err = json.Unmarshal(envelope.Meta, &details); err != nil || details == nil {
			return contextResponseFailure(mutating, "YClients rejection details are missing", err)
		}
		return &APIError{StatusCode: response.StatusCode, Message: "request rejected"}
	}
	if mode.info != nil {
		mode.info.Meta = envelope.Meta
	}
	if data != nil {
		if len(envelope.Data) == 0 || !mode.classic && bytes.Equal(bytes.TrimSpace(envelope.Data), []byte("null")) {
			return contextResponseFailure(mutating, "YClients response data is missing", nil)
		}
		if err = json.Unmarshal(envelope.Data, data); err != nil {
			return contextResponseFailure(mutating, "cannot decode YClients response data", err)
		}
	}
	if meta != nil {
		if len(envelope.Meta) == 0 || !mode.classic && bytes.Equal(bytes.TrimSpace(envelope.Meta), []byte("null")) {
			return contextResponseFailure(mutating, "YClients response metadata is missing", nil)
		}
		if err = json.Unmarshal(envelope.Meta, meta); err != nil {
			return contextResponseFailure(mutating, "cannot decode YClients response metadata", err)
		}
	}
	return nil
}

// Only classify an explicit RFC 6750 challenge. A bare 401 is ambiguous.
func bearerError(header http.Header, code string) bool {
	for _, challenge := range header.Values("WWW-Authenticate") {
		scheme, params, ok := strings.Cut(challenge, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			continue
		}
		for _, param := range strings.Split(params, ",") {
			key, value, _ := strings.Cut(param, "=")
			if strings.EqualFold(strings.TrimSpace(key), "error") && (strings.TrimSpace(value) == `"`+code+`"` || strings.TrimSpace(value) == code) {
				return true
			}
		}
	}
	return false
}
