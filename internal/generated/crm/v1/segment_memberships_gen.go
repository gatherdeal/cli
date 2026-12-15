// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:2c565ec17645bbfcabc4fd053077609f073dc6174c3abfb24f99d2e0da28c01b.
package crmv1

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// FetchSegmentMemberships calls GET /v1/segment-memberships (crm.segment_memberships.list).
//
// FetchSegmentMemberships lists the memberships the caller may read, shaped as
// crm.segment_membership.created. It bootstraps or resynchronizes the event
// feed.
func (c *Client) FetchSegmentMemberships(ctx context.Context, input *FetchSegmentMembershipsInput, opts ...RequestOption) (*FetchSegmentMembershipsOutput, error) {
	var out FetchSegmentMembershipsOutput
	if err := c.callFetchSegmentMemberships(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchSegmentMemberships(ctx context.Context, input *FetchSegmentMembershipsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/segment-memberships"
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
		if input.SegmentID != "" {
			q.Set("segment_id", input.SegmentID)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchSegmentMembershipsAll walks forward through every page of FetchSegmentMemberships with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchSegmentMembershipsAll(ctx context.Context, input *FetchSegmentMembershipsInput, opts ...RequestOption) iter.Seq2[SegmentMembershipSnapshot, error] {
	return func(yield func(SegmentMembershipSnapshot, error) bool) {
		var zero SegmentMembershipSnapshot
		var in FetchSegmentMembershipsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchSegmentMembershipsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchSegmentMemberships(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Memberships
			if page == nil {
				yield(zero, errors.New("FetchSegmentMembershipsAll: response has no page"))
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
				yield(zero, errors.New("FetchSegmentMembershipsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchSegmentMembershipsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// BatchAddSegmentMemberships calls POST /v1/segment-memberships/batch-add (crm.segment_memberships.batch_add).
//
// Adds contacts to static segments in one atomic batch of up to 100 distinct
// segment-and-contact pairs.
func (c *Client) BatchAddSegmentMemberships(ctx context.Context, input *BatchInputBatchAddSegmentMembershipItem, opts ...RequestOption) (*BatchOutputSegmentMembershipAddResult, error) {
	var out BatchOutputSegmentMembershipAddResult
	if err := c.callBatchAddSegmentMemberships(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callBatchAddSegmentMemberships(ctx context.Context, input *BatchInputBatchAddSegmentMembershipItem, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/segment-memberships/batch-add"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// BatchRemoveSegmentMemberships calls POST /v1/segment-memberships/batch-remove (crm.segment_memberships.batch_remove).
//
// Removes contacts from static segments in one atomic batch of up to 100
// distinct segment-and-contact pairs.
func (c *Client) BatchRemoveSegmentMemberships(ctx context.Context, input *BatchInputBatchRemoveSegmentMembershipItem, opts ...RequestOption) (*BatchOutputSegmentMembershipRemoveResult, error) {
	var out BatchOutputSegmentMembershipRemoveResult
	if err := c.callBatchRemoveSegmentMemberships(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callBatchRemoveSegmentMemberships(ctx context.Context, input *BatchInputBatchRemoveSegmentMembershipItem, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/segment-memberships/batch-remove"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
