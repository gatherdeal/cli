// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:79ca4efb3006fcc2997eab874b5174ce62cbd99f2c55f15e7c869718f13399ed.
package whatsappv1

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"net/url"
)

// CreateGroupRequest calls POST /v1/group-requests (whatsapp.group_requests.create).
//
// Create a WhatsApp group, add members or rename a group. Use a unique
// idempotency key for each intended change. Reuse the same key to retrieve its
// current status without repeating the operation.
func (c *Client) CreateGroupRequest(ctx context.Context, input *CreateGroupRequestInput, opts ...RequestOption) (*CreateGroupRequestOutput, error) {
	var out CreateGroupRequestOutput
	if err := c.callCreateGroupRequest(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateGroupRequest(ctx context.Context, input *CreateGroupRequestInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/group-requests"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// GetGroupRequest calls GET /v1/group-requests/:group_request_id (whatsapp.group_requests.get).
//
// GetGroupRequest returns the current request and each member's outcome.
// Poll while pending.
func (c *Client) GetGroupRequest(ctx context.Context, input *GetGroupRequestInput, opts ...RequestOption) (*GetGroupRequestOutput, error) {
	var out GetGroupRequestOutput
	if err := c.callGetGroupRequest(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetGroupRequest(ctx context.Context, input *GetGroupRequestInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetGroupRequest: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/group-requests/%s", url.PathEscape(input.GroupRequestID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// PreviewCreateGroupRequest calls POST /v1/group-requests/preview (whatsapp.group_requests.preview_create).
//
// PreviewCreateGroupRequest checks the group change and identifies suppressed
// members without contacting WhatsApp.
func (c *Client) PreviewCreateGroupRequest(ctx context.Context, input *PreviewCreateGroupRequestInput, opts ...RequestOption) (*PreviewCreateGroupRequestOutput, error) {
	var out PreviewCreateGroupRequestOutput
	if err := c.callPreviewCreateGroupRequest(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPreviewCreateGroupRequest(ctx context.Context, input *PreviewCreateGroupRequestInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/group-requests/preview"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
