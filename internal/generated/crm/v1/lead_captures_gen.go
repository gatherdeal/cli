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

// ListLeadCaptures calls GET /v1/lead-captures (crm.lead_captures.list).
//
// ListLeadCaptures lists Form submissions by state in the caller's permitted
// outlets.
func (c *Client) ListLeadCaptures(ctx context.Context, input *ListLeadCapturesInput, opts ...RequestOption) (*ListLeadCapturesOutput, error) {
	var out ListLeadCapturesOutput
	if err := c.callListLeadCaptures(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListLeadCaptures(ctx context.Context, input *ListLeadCapturesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/lead-captures"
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
		if input.State != "" {
			q.Set("state", string(input.State))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListLeadCapturesAll walks forward through every page of ListLeadCaptures with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListLeadCapturesAll(ctx context.Context, input *ListLeadCapturesInput, opts ...RequestOption) iter.Seq2[LeadCapture, error] {
	return func(yield func(LeadCapture, error) bool) {
		var zero LeadCapture
		var in ListLeadCapturesInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListLeadCapturesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListLeadCaptures(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.LeadCaptures
			if page == nil {
				yield(zero, errors.New("ListLeadCapturesAll: response has no page"))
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
				yield(zero, errors.New("ListLeadCapturesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListLeadCapturesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}
