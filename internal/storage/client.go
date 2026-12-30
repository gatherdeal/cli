// Package storage binds the CLI to the published Storage API and to the signed
// URLs it answers.
package storage

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	storagev1 "github.com/gatherdeal/cli/internal/generated/storage/v1"
	"github.com/gatherdeal/cli/internal/httpx"
	"github.com/gatherdeal/cli/internal/output"
)

// transferTimeout bounds one signed URL request: a file is at most 200 MiB.
const transferTimeout = 15 * time.Minute

// Client calls the Storage API with the CLI's credential. Signed URLs are
// reached without it.
type Client struct {
	http     *http.Client
	transfer *http.Client
	root     string
}

// New returns a client of the API at base; signed URLs use transport, nil
// for the default one.
func New(h *http.Client, transport http.RoundTripper, base string) (*Client, error) {
	root, ok := strings.CutSuffix(base, "/"+storagev1.Version)
	if !ok || root == "" {
		return nil, output.Errorf(output.ExitUnclassified, output.CodeDiscoveryInvalid, "unsupported Storage base URL %s", base)
	}
	if _, err := storagev1.NewClient(root, h); err != nil {
		return nil, output.Errorf(output.ExitUnclassified, output.CodeDiscoveryInvalid, "invalid Storage base URL").WithCause(err)
	}
	if transport == nil {
		// A signed PUT carries the returned headers only: no Accept-Encoding.
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.DisableCompression = true
		transport = t
	}
	transfer := &http.Client{
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Timeout:       transferTimeout,
	}
	return &Client{http: h, transfer: transfer, root: root}, nil
}

// Invoke runs a generated binding and returns the success bytes and the
// correlation id.
func (c *Client) Invoke(ctx context.Context, binding storagev1.CLIBinding, input any, outlet, key string, write bool) (jsontext.Value, string, error) {
	d := &httpx.ResponseDoer{Next: c.http, OutletID: outlet}
	api, err := storagev1.NewClient(c.root, d)
	if err != nil {
		return nil, "", err
	}
	raw, err := binding.Invoke(ctx, api, input, key)
	if err != nil {
		err = d.WithRetryAfter(classify(ctx, d, err, write))
	}
	return raw, d.CorrelationID, err
}

func classify(ctx context.Context, d *httpx.ResponseDoer, err error, write bool) error {
	var p *storagev1.Problem
	if errors.As(err, &p) {
		return httpx.ProblemError(&httpx.Problem{Type: p.Type, Title: p.Title, Status: p.Status, Detail: p.Detail, Instance: p.Instance, Code: p.Code, Retryable: p.Retryable, RetryAfterMS: p.RetryAfterMS, CorrelationID: p.CorrelationID, Details: p.Details, Errors: p.Errors, ContentLanguage: p.ContentLanguage}, d.Problem).WithCause(err)
	}
	var s *storagev1.StatusError
	if errors.As(err, &s) && (!write || s.HTTPStatus >= 400 && s.HTTPStatus < 500) {
		return httpx.StatusError(s.HTTPStatus, s.CorrelationID).WithCause(err)
	}
	if write {
		return output.UnknownWriteOutcome(err)
	}
	var protocol *storagev1.ProtocolError
	if errors.As(err, &protocol) {
		return httpx.ProtocolError(protocol.HTTPStatus, protocol.CorrelationID, protocol.Reason).WithCause(err)
	}
	return httpx.TransportError(ctx, err)
}

func binding(id string) storagev1.CLIBinding {
	for _, b := range storagev1.CLIBindings() {
		if b.PublicID == id {
			return b
		}
	}
	panic("missing generated binding: " + id)
}

var (
	uploadBinding = binding("storage.files.upload")
	readBinding   = binding("storage.files.read")
)

// Create reserves a file and returns its id and, while its bytes are awaited,
// where to send them.
func (c *Client) Create(ctx context.Context, in *storagev1.CreateFileUploadInput, outlet, key string) (*storagev1.CreateFileUploadOutput, string, error) {
	raw, correlation, err := c.Invoke(ctx, uploadBinding, in, outlet, key, true)
	if err != nil {
		return nil, correlation, err
	}
	var out storagev1.CreateFileUploadOutput
	if err := json.Unmarshal(raw, &out); err != nil || out.FileID == "" {
		return nil, correlation, output.UnknownWriteOutcome(httpx.ProtocolError(http.StatusOK, correlation, "response has no file_id"))
	}
	return &out, correlation, nil
}

// Read returns the state of one file.
func (c *Client) Read(ctx context.Context, fileID, outlet string) (*storagev1.FileRead, string, error) {
	in := &storagev1.ReadPublicFilesInput{Items: []storagev1.FileReadItem{{FileID: fileID}}}
	raw, correlation, err := c.Invoke(ctx, readBinding, in, outlet, "", false)
	if err != nil {
		return nil, correlation, err
	}
	var out storagev1.ReadFilesOutput
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Results.Items) != 1 {
		return nil, correlation, httpx.ProtocolError(http.StatusOK, correlation, "response has no file result")
	}
	item := out.Results.Items[0]
	if p := item.Problem; p != nil {
		return nil, correlation, httpx.ProblemError(&httpx.Problem{Type: p.Type, Title: p.Title, Status: p.Status, Detail: p.Detail, Code: p.Code, Retryable: p.Retryable, RetryAfterMS: p.RetryAfterMS, CorrelationID: correlation, Details: p.Details}, nil)
	}
	if item.Data == nil {
		return nil, correlation, httpx.ProtocolError(http.StatusOK, correlation, "response has no file result")
	}
	return item.Data, correlation, nil
}

// Put sends size bytes to the signed target with exactly its headers and
// returns the HTTP status. The error never names the URL.
func (c *Client) Put(ctx context.Context, target *storagev1.FileUploadTarget, body io.Reader, size int64) (int, error) {
	req, err := http.NewRequestWithContext(ctx, target.Method, target.URL, io.NopCloser(body))
	if err != nil {
		return 0, errors.New("invalid upload URL")
	}
	// An empty value keeps the default User-Agent off the request.
	req.Header.Set("User-Agent", "")
	for name, value := range target.Headers {
		req.Header.Set(name, value)
	}
	req.ContentLength = size
	resp, err := c.transfer.Do(req)
	if err != nil {
		return 0, httpx.TransportError(ctx, err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}

// Get copies the bytes at a signed URL to w. The error never names the URL.
func (c *Client) Get(ctx context.Context, signedURL string, w io.Writer) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, signedURL, nil)
	if err != nil {
		return 0, output.Errorf(output.ExitUnclassified, output.CodeProtocol, "invalid download URL")
	}
	// The bytes as stored, not transparently decompressed.
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := c.transfer.Do(req)
	if err != nil {
		return 0, httpx.TransportError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, output.Errorf(output.ExitUnavailable, output.CodeUpstream, "the download answered HTTP %d", resp.StatusCode)
	}
	n, err := io.Copy(w, resp.Body)
	if err != nil {
		return n, output.Errorf(output.ExitUnavailable, output.CodeNetwork, "the download did not complete").WithCause(err)
	}
	return n, nil
}
