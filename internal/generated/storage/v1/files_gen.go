// Code generated automatically. DO NOT EDIT.
// Contract: storage v1, bundle digest sha256:9646886aca3fbddaab247796ed1c8261deb4616e82fa514984d8ff3228fcd98e.
package storagev1

import (
	"context"
	"encoding/json/jsontext"
	"net/http"
)

// ReadPublicFiles calls POST /v1/files/public-reads (storage.files.read).
//
// ReadPublicFiles answers the state of 1 to 100 files of the caller's
// organization and, for each one that has its bytes, a download URL valid
// for one to two hours. A file the caller may not read is not found, also the
// caller's own upload. Treat the URL as opaque and do not store it.
func (c *Client) ReadPublicFiles(ctx context.Context, input *ReadPublicFilesInput, opts ...RequestOption) (*ReadFilesOutput, error) {
	var out ReadFilesOutput
	if err := c.callReadPublicFiles(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callReadPublicFiles(ctx context.Context, input *ReadPublicFilesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/files/public-reads"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// CreateFileUpload calls POST /v1/files/uploads (storage.files.upload).
//
// Creates a file at the outlet of the call and returns where to PUT its bytes,
// once and with exactly the declared size. A 412 or 409 answer to the PUT,
// or a lost one, does not say whether the bytes are there: read the state of
// the file. The PUT URL ends one hour after creation. Without bytes the file is
// removed after about 75 minutes. The file holds its space from creation on;
// a removed upload without bytes holds it until that cleanup. Repeating with
// the same Idempotency-Key returns the same file: a new URL for the rest of
// the first hour while the bytes are awaited, none once they arrived, not found
// once the file is gone.
func (c *Client) CreateFileUpload(ctx context.Context, input *CreateFileUploadInput, opts ...RequestOption) (*CreateFileUploadOutput, error) {
	var out CreateFileUploadOutput
	if err := c.callCreateFileUpload(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateFileUpload(ctx context.Context, input *CreateFileUploadInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/files/uploads"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
