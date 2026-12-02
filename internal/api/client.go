// Package api is a small HTTP client for the Biznet GIO Portal API.
//
// Two things make this package different from a plain REST client:
//   - responses are wrapped in an envelope {success, code, message, data}, but some
//     endpoints return a bare array or object without the envelope;
//   - IDs and numbers are sent as strings ("740") on some endpoints, and as
//     numbers on others. All numeric fields use Num.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the production portal endpoint.
const DefaultBaseURL = "https://api.portal.biznetgio.com/v1"

const (
	defaultTimeout = 30 * time.Second
	maxAttempts    = 3
)

// Client calls the Portal API with an x-token header.
type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

// New creates a client. baseURL and timeout may be empty; defaults are used.
func New(baseURL, token string, timeout time.Duration) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTP: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				// The default is 10 seconds, which is too short for this portal.
				TLSHandshakeTimeout: timeout,
			},
		},
	}
}

// Error marks a failed response, either non-2xx or success=false in the envelope.
type Error struct {
	Status int
	Code   int
	Msg    string
	Body   string
}

func (e *Error) Error() string {
	msg := e.Msg
	if msg == "" {
		msg = http.StatusText(e.Status)
	}
	if e.Code != 0 && e.Code != e.Status {
		return fmt.Sprintf("biznetgio: http %d, code %d: %s", e.Status, e.Code, msg)
	}
	return fmt.Sprintf("biznetgio: http %d: %s", e.Status, msg)
}

// Retryable is true when the request should be retried (rate limit or server error).
func (e *Error) Retryable() bool {
	switch e.Status {
	case http.StatusTooManyRequests,
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	}
	return false
}

// IsNotFound reports whether this error means the object does not exist. The portal
// sometimes sends HTTP 200 with code 404 in the envelope, so both are checked.
func IsNotFound(err error) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.Status == http.StatusNotFound || e.Code == http.StatusNotFound
	}
	return false
}

type envelope struct {
	Success *bool           `json:"success"`
	Code    Num             `json:"code"`
	Message json.RawMessage `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// Do calls the API and puts the "data" content (or the full body when there is no
// envelope) into out. out may be nil.
func (c *Client) Do(ctx context.Context, method, path string, in, out any) error {
	_, err := c.do(ctx, method, path, in, out)
	return err
}

// DoRaw is like Do but returns the raw body, for endpoints with
// undocumented fields (for example, the private key in the create keypair response).
func (c *Client) DoRaw(ctx context.Context, method, path string, in, out any) ([]byte, error) {
	return c.do(ctx, method, path, in, out)
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) ([]byte, error) {
	var body []byte
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, fmt.Errorf("biznetgio: encode request: %w", err)
		}
		body = b
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if attempt > 1 {
			if err := sleep(ctx, backoff(attempt)); err != nil {
				return nil, err
			}
		}
		raw, status, err := c.send(ctx, method, path, body)
		if err != nil {
			// GET is safe to retry (TLS timeouts and resets are common). POST/PUT/
			// DELETE are not retried on purpose: an order could be duplicated if the
			// request arrived but the response was lost.
			if method == http.MethodGet && attempt < maxAttempts {
				continue
			}
			return nil, err
		}
		if status >= 200 && status <= 299 {
			return raw, decode(status, raw, out)
		}
		lastErr = newError(status, raw)
		var e *Error
		if errors.As(lastErr, &e) && !e.Retryable() {
			return nil, lastErr
		}
	}
	return nil, lastErr
}

func (c *Client) send(ctx context.Context, method, path string, body []byte) ([]byte, int, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("x-token", c.Token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return raw, resp.StatusCode, nil
}

func decode(status int, raw []byte, out any) error {
	payload := raw

	var env envelope
	if err := json.Unmarshal(raw, &env); err == nil && (env.Success != nil || len(env.Data) > 0) {
		if env.Success != nil && !*env.Success {
			return &Error{
				Status: status,
				Code:   int(env.Code.Int64()),
				Msg:    messageText(env.Message),
				Body:   string(raw),
			}
		}
		if len(env.Data) > 0 && string(env.Data) != "null" {
			payload = env.Data
		}
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(payload, out); err != nil {
		return &Error{Status: status, Msg: fmt.Sprintf("decode response: %v", err), Body: string(raw)}
	}
	return nil
}

func newError(status int, raw []byte) error {
	e := &Error{Status: status, Body: string(raw)}
	var env envelope
	if json.Unmarshal(raw, &env) == nil {
		e.Code = int(env.Code.Int64())
		e.Msg = messageText(env.Message)
	}
	if e.Msg == "" && len(raw) > 0 {
		e.Msg = strings.TrimSpace(string(raw))
	}
	return e
}

// messageText cleans up the message field, which can be a string or an object
// (FastAPI sends {"detail": ...} for validation errors).
func messageText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return strings.TrimSpace(string(raw))
}

func backoff(attempt int) time.Duration {
	switch attempt {
	case 2:
		return 500 * time.Millisecond
	case 3:
		return 2 * time.Second
	default:
		return 4 * time.Second
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// Num holds a number that may arrive as a number or a quoted string.
type Num int64

func (n *Num) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(strings.Trim(string(b), `"`))
	if s == "" || s == "null" {
		*n = 0
		return nil
	}
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		*n = Num(v)
		return nil
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		*n = Num(int64(f))
		return nil
	}
	return fmt.Errorf("biznetgio: %q is not a number", s)
}

func (n Num) Int64() int64   { return int64(n) }
func (n Num) Bool() bool     { return n != 0 }
func (n Num) String() string { return strconv.FormatInt(int64(n), 10) }
