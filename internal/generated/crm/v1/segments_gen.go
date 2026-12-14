// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:5aab526b0647339988ef745cbfdfdf3bbaaffce71e5c137ab533cb2708a489e9.
package crmv1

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

// FetchSegments calls GET /v1/segments (crm.segments.list).
//
// FetchSegments lists the organization's segments. A segment whose criteria the
// caller may not read is listed as restricted, without counts.
func (c *Client) FetchSegments(ctx context.Context, input *FetchSegmentsInput, opts ...RequestOption) (*FetchSegmentsOutput, error) {
	var out FetchSegmentsOutput
	if err := c.callFetchSegments(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchSegments(ctx context.Context, input *FetchSegmentsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/segments"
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
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchSegmentsAll walks forward through every page of FetchSegments with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchSegmentsAll(ctx context.Context, input *FetchSegmentsInput, opts ...RequestOption) iter.Seq2[Segment, error] {
	return func(yield func(Segment, error) bool) {
		var zero Segment
		var in FetchSegmentsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchSegmentsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchSegments(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Segments
			if page == nil {
				yield(zero, errors.New("FetchSegmentsAll: response has no page"))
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
				yield(zero, errors.New("FetchSegmentsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchSegmentsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateSegment calls POST /v1/segments (crm.segments.create).
//
// Creates a contact segment and returns its ID. A static segment (the default)
// takes members from segment membership batch add. A dynamic segment (kind
// dynamic) takes criteria and an optional consent clause, and its members are
// evaluated in the background: its evaluation_state is pending until the first
// full evaluation completes.
func (c *Client) CreateSegment(ctx context.Context, input *CreateSegmentInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateSegment(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateSegment(ctx context.Context, input *CreateSegmentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/segments"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// DeleteSegment calls DELETE /v1/segments/:segment_id (crm.segments.delete).
//
// DeleteSegment deletes a segment. Its members leave in the background,
// each with a crm.segment_membership.deleted event.
func (c *Client) DeleteSegment(ctx context.Context, input *DeleteSegmentInput, opts ...RequestOption) error {
	return c.callDeleteSegment(ctx, input, nil, nil, opts)
}

func (c *Client) callDeleteSegment(ctx context.Context, input *DeleteSegmentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("DeleteSegment: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/segments/%s", url.PathEscape(input.SegmentID))
	return c.do(ctx, http.MethodDelete, path, nil, nil, out, raw, opts)
}

// GetSegment calls GET /v1/segments/:segment_id (crm.segments.get).
//
// GetSegment retrieves one segment and the number of its live members the
// caller may read.
func (c *Client) GetSegment(ctx context.Context, input *GetSegmentInput, opts ...RequestOption) (*GetSegmentOutput, error) {
	var out GetSegmentOutput
	if err := c.callGetSegment(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetSegment(ctx context.Context, input *GetSegmentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetSegment: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/segments/%s", url.PathEscape(input.SegmentID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// UpdateSegment calls PATCH /v1/segments/:segment_id (crm.segments.update).
//
// UpdateSegment renames or redescribes a segment of either kind; criteria and
// consent apply to dynamic segments.
func (c *Client) UpdateSegment(ctx context.Context, input *UpdateSegmentInput, opts ...RequestOption) error {
	return c.callUpdateSegment(ctx, input, nil, nil, opts)
}

func (c *Client) callUpdateSegment(ctx context.Context, input *UpdateSegmentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UpdateSegment: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/segments/%s", url.PathEscape(input.SegmentID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}
