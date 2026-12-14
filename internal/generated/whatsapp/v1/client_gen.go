// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:374999929ff24d2f026e79872a33b7b5535563449a376391efa0909a192c1854.

// Package whatsappv1 calls the published whatsapp v1 operations
// described by contracts/whatsapp/v1/openapi.json. It imports the
// standard library only.
//
// The caller supplies a [Doer]; it owns authentication, redirect policy,
// timeouts and logging. Generated code sets no credentials and retries
// nothing ([ShouldRetry] is the shared retry policy for callers that do).
// Responses follow the header-aware decode contract (see errors_gen.go): a
// 2xx application/json success envelope becomes the typed output, a non-2xx
// application/problem+json document becomes a [*Problem], any other non-2xx
// a [*StatusError] and a contract violation a [*ProtocolError].
package whatsappv1

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	// Service is the service whose published operations this package calls.
	Service = "whatsapp"
	// Version is the API version of the contract.
	Version = "v1"
	// BundleDigest is the digest of the public contract this package was
	// generated from (see contracts/manifest.json).
	BundleDigest = "sha256:374999929ff24d2f026e79872a33b7b5535563449a376391efa0909a192c1854"
	// DefaultBaseURL is the production service root; request paths
	// ("/v1/...") are appended to it.
	DefaultBaseURL = "https://api.gatherdeal.ai/whatsapp"
	// MaxResponseBytes bounds the response body a call reads.
	MaxResponseBytes = 32 << 20
	// CorrelationHeader is the response header carrying the correlation id.
	CorrelationHeader = "X-Correlation-Id"
)

// ErrNilInput reports a call whose input carries required path parameters
// but was nil.
var ErrNilInput = errors.New("whatsapp: input is required")

// EmptyIdempotencyKeyError reports an explicitly supplied empty or
// whitespace-only idempotency key. The client returns it before sending a request.
type EmptyIdempotencyKeyError struct{}

func (*EmptyIdempotencyKeyError) Error() string {
	return "whatsapp: idempotency key must not be blank"
}

// Doer sends one HTTP request. *http.Client implements it.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client calls the published operations through a [Doer].
type Client struct {
	baseURL string
	doer    Doer
}

// NewClient returns a client rooted at baseURL, the service root that
// request paths are appended to (for example [DefaultBaseURL]). baseURL must
// be an absolute http or https URL without user info, query or fragment.
func NewClient(baseURL string, doer Doer) (*Client, error) {
	if doer == nil {
		return nil, errors.New("whatsapp: nil Doer")
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("whatsapp: base URL: %w", err)
	}
	if (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.Opaque != "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, fmt.Errorf("whatsapp: base URL %q must be an absolute http(s) URL without user info, query or fragment", baseURL)
	}
	return &Client{
		baseURL: strings.TrimSuffix(u.String(), "/"),
		doer:    doer,
	}, nil
}

// do sends one request and decodes its response into out (nil for an empty
// output). path is already escaped.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any, raw *jsontext.Value, opts []RequestOption) error {
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("whatsapp: encode request: %w", err)
		}
		reader = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return fmt.Errorf("whatsapp: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json, "+ProblemMediaType)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, opt := range opts {
		if opt != nil {
			opt(req)
			if keys := req.Header.Values("Idempotency-Key"); len(keys) > 0 && strings.TrimSpace(keys[0]) == "" {
				return &EmptyIdempotencyKeyError{}
			}
		}
	}
	resp, err := c.doer.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil {
		// A failure while reading is a transport error, not a response.
		return fmt.Errorf("whatsapp: read response body: %w", err)
	}
	if err := decodeResponse(resp.StatusCode, resp.Header, data, out); err != nil {
		return err
	}
	if raw != nil && len(data) > 0 {
		*raw = data
	}
	return nil
}

// WithIdempotencyKey supplies a caller-persisted key for a logical call.
// An empty or whitespace-only key returns [*EmptyIdempotencyKeyError] before
// the HTTP request is sent. Omit the option to let a keyed operation generate a fresh key.
func WithIdempotencyKey(key string) RequestOption {
	return func(req *http.Request) { req.Header.Set("Idempotency-Key", key) }
}

func withDefaultIdempotencyKey(req *http.Request) {
	if req.Header.Get("Idempotency-Key") != "" {
		return
	}
	req.Header.Set("Idempotency-Key", rand.Text())
}

// WithIfMatch sends the resource's entity tag as an If-Match precondition.
func WithIfMatch(etag string) RequestOption {
	return func(req *http.Request) { req.Header.Set("If-Match", etag) }
}
