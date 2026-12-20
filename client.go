// Package tsetmc is a typed client for the public Tehran Stock Exchange
// Technology Management Company (TSETMC) CDN API.
package tsetmc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultBaseURL is the public TSETMC CDN API root.
const DefaultBaseURL = "https://cdn.tsetmc.com/api/"

// Config configures a Client. Its zero value uses the public CDN and a
// 30-second HTTP timeout.
type Config struct {
	// BaseURL overrides the API root, including its path prefix.
	BaseURL string
	// HTTPClient supplies the transport, timeout and redirect policy. It must
	// be safe for concurrent use and must not be modified after construction.
	HTTPClient *http.Client
}

// Client sends read-only TSETMC requests. Use NewClient to construct one.
// A Client is safe for concurrent use.
type Client struct {
	baseURL url.URL
	http    *http.Client
}

// NewClient constructs a client without making a network request.
func NewClient(config Config) (*Client, error) {
	base := config.BaseURL
	if base == "" {
		base = DefaultBaseURL
	}
	u, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("tsetmc: invalid API root: %w", err)
	}
	if (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" ||
		u.User != nil || u.Opaque != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, errors.New("tsetmc: API root must be an HTTP(S) URL without credentials, a query, or a fragment")
	}

	client := config.HTTPClient
	if client == nil {
		client = &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	return &Client{baseURL: *u, http: client}, nil
}

// HTTPError reports a non-2xx response from the CDN.
type HTTPError struct {
	// Path is the escaped path of the request.
	Path string
	// StatusCode is the upstream HTTP status code.
	StatusCode int
	// RetryAfter contains the upstream Retry-After header when supplied.
	RetryAfter string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("tsetmc: GET %s: HTTP %d", e.Path, e.StatusCode)
}

// ResponseError reports a successful HTTP response with an invalid body.
type ResponseError struct {
	// Path is the escaped path of the request.
	Path string
	// Err explains the response shape or decoding failure.
	Err error
}

func (e *ResponseError) Error() string {
	return fmt.Sprintf("tsetmc: GET %s: invalid response: %v", e.Path, e.Err)
}

func (e *ResponseError) Unwrap() error { return e.Err }

func (c *Client) request(ctx context.Context, route, query, accept string, parts ...pathPart) (*http.Response, error) {
	u := c.baseURL
	p := strings.TrimRight(u.Path, "/") + "/" + route
	escaped := strings.TrimRight(u.EscapedPath(), "/") + "/" + route
	for _, part := range parts {
		s, err := part.segment()
		if err != nil {
			return nil, fmt.Errorf("tsetmc: %s: %w", route, err)
		}
		p += "/" + s
		escaped += "/" + url.PathEscape(s)
	}
	u.Path, u.RawPath, u.RawQuery = p, escaped, query
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.Request == nil {
		resp.Request = req
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, &HTTPError{Path: escaped, StatusCode: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")}
	}
	return resp, nil
}

func (c *Client) getJSON(ctx context.Context, route, query string, decode func(*json.Decoder) error, parts ...pathPart) error {
	resp, err := c.request(ctx, route, query, "application/json", parts...)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	decoder := json.NewDecoder(resp.Body)
	if err := decode(decoder); err != nil {
		return &ResponseError{Path: resp.Request.URL.EscapedPath(), Err: err}
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errors.New("body contains more than one JSON value")
		}
		return &ResponseError{Path: resp.Request.URL.EscapedPath(), Err: err}
	}
	return nil
}

func required(present bool, field string) error {
	if !present {
		return fmt.Errorf("missing or null %q", field)
	}
	return nil
}

func (c *Client) getFile(ctx context.Context, route, accept string, validate func([]byte) bool, parts ...pathPart) ([]byte, error) {
	resp, err := c.request(ctx, route, "", accept, parts...)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &ResponseError{Path: resp.Request.URL.EscapedPath(), Err: err}
	}
	if !validate(body) {
		return nil, &ResponseError{Path: resp.Request.URL.EscapedPath(), Err: errors.New("unexpected file format")}
	}
	return body, nil
}
