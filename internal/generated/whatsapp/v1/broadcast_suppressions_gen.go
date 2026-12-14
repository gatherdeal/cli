// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:374999929ff24d2f026e79872a33b7b5535563449a376391efa0909a192c1854.
package whatsappv1

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// FetchBroadcastSuppressions calls GET /v1/broadcast-suppressions (whatsapp.broadcast_suppressions.list).
//
// FetchBroadcastSuppressions lists broadcast suppression entries visible to the
// caller, optionally filtered by phone number. Use when checking which numbers
// are excluded from broadcast delivery.
func (c *Client) FetchBroadcastSuppressions(ctx context.Context, input *FetchBroadcastSuppressionsInput, opts ...RequestOption) (*FetchBroadcastSuppressionsOutput, error) {
	var out FetchBroadcastSuppressionsOutput
	if err := c.callFetchBroadcastSuppressions(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchBroadcastSuppressions(ctx context.Context, input *FetchBroadcastSuppressionsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/broadcast-suppressions"
	q := url.Values{}
	if input != nil {
		if input.Page != 0 {
			q.Set("page", strconv.FormatInt(int64(input.Page), 10))
		}
		if input.PageSize != 0 {
			q.Set("limit", strconv.FormatInt(int64(input.PageSize), 10))
		}
		if input.After != "" {
			q.Set("after", input.After)
		}
		if input.Before != "" {
			q.Set("before", input.Before)
		}
		if input.Total != "" {
			q.Set("total", string(input.Total))
		}
		if input.SortBy != "" {
			q.Set("sort", input.SortBy)
		}
		if input.To != "" {
			q.Set("to", input.To)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchBroadcastSuppressionsAll walks forward through every page of FetchBroadcastSuppressions with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchBroadcastSuppressionsAll(ctx context.Context, input *FetchBroadcastSuppressionsInput, opts ...RequestOption) iter.Seq2[BroadcastSuppression, error] {
	return func(yield func(BroadcastSuppression, error) bool) {
		var zero BroadcastSuppression
		var in FetchBroadcastSuppressionsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchBroadcastSuppressionsAll: before is not supported; the iterator walks forward only"))
			return
		}
		in.Page = 0
		in.Total = "none"
		if in.PageSize == 0 {
			in.PageSize = 100
		}
		seen := map[string]struct{}{}
		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			out, err := c.FetchBroadcastSuppressions(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Suppressions
			if page.Data == nil {
				yield(zero, errors.New("FetchBroadcastSuppressionsAll: response has no page"))
				return
			}
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasNextPage {
				return
			}
			if page.NextCursor == "" {
				yield(zero, errors.New("FetchBroadcastSuppressionsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchBroadcastSuppressionsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateBroadcastSuppression calls POST /v1/broadcast-suppressions (whatsapp.broadcast_suppressions.create).
//
// Adds a phone number to the organization's broadcast suppression list.
// Suppresses pending recipients and queued recipients whose sends are still
// pending.
func (c *Client) CreateBroadcastSuppression(ctx context.Context, input *CreateBroadcastSuppressionInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateBroadcastSuppression(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateBroadcastSuppression(ctx context.Context, input *CreateBroadcastSuppressionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/broadcast-suppressions"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// DeleteBroadcastSuppression calls DELETE /v1/broadcast-suppressions/:suppression_id (whatsapp.broadcast_suppressions.delete).
//
// DeleteBroadcastSuppression removes a number from the broadcast suppression
// list while leaving previously suppressed recipients suppressed. Use when
// allowing the number to receive future broadcasts.
func (c *Client) DeleteBroadcastSuppression(ctx context.Context, input *DeleteBroadcastSuppressionInput, opts ...RequestOption) error {
	return c.callDeleteBroadcastSuppression(ctx, input, nil, nil, opts)
}

func (c *Client) callDeleteBroadcastSuppression(ctx context.Context, input *DeleteBroadcastSuppressionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("DeleteBroadcastSuppression: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcast-suppressions/%s", url.PathEscape(input.SuppressionID))
	return c.do(ctx, http.MethodDelete, path, nil, nil, out, raw, opts)
}

// BatchCreateBroadcastSuppressions calls POST /v1/broadcast-suppressions/batch-create (whatsapp.broadcast_suppressions.batch_create).
//
// Adds up to 100 distinct, previously unsuppressed phone numbers to the
// organization’s broadcast suppression list atomically. Use when excluding
// numbers from current and future broadcasts. MCP requests are limited to 256
// KiB.
func (c *Client) BatchCreateBroadcastSuppressions(ctx context.Context, input *BatchInputBatchCreateBroadcastSuppressionItem, opts ...RequestOption) (*BatchOutputBatchCreateBroadcastSuppressionResult, error) {
	var out BatchOutputBatchCreateBroadcastSuppressionResult
	if err := c.callBatchCreateBroadcastSuppressions(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callBatchCreateBroadcastSuppressions(ctx context.Context, input *BatchInputBatchCreateBroadcastSuppressionItem, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/broadcast-suppressions/batch-create"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
