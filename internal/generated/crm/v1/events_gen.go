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

// SubscribeEvents calls GET /v1/events (crm.events.subscribe).
func (c *Client) SubscribeEvents(ctx context.Context, input *FeedParams, feed Feed[CRMEvent], opts ...RequestOption) error {
	if input == nil {
		return ErrNilInput
	}
	path := "/v1/events"
	q := url.Values{}
	if len(input.Types) > 0 {
		q["types"] = input.Types
	}
	return subscribeFeed(ctx, c, http.MethodGet, path, q, feed, opts)
}

// FetchContactSnapshots calls GET /v1/events/contacts (crm.contact_snapshots.list).
//
// FetchContactSnapshots lists the contact state used to bootstrap or
// resynchronize the CRM event feed.
func (c *Client) FetchContactSnapshots(ctx context.Context, input *FetchContactSnapshotsInput, opts ...RequestOption) (*FetchContactSnapshotsOutput, error) {
	var out FetchContactSnapshotsOutput
	if err := c.callFetchContactSnapshots(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchContactSnapshots(ctx context.Context, input *FetchContactSnapshotsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/events/contacts"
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

// FetchContactSnapshotsAll walks forward through every page of FetchContactSnapshots with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchContactSnapshotsAll(ctx context.Context, input *FetchContactSnapshotsInput, opts ...RequestOption) iter.Seq2[ContactSnapshot, error] {
	return func(yield func(ContactSnapshot, error) bool) {
		var zero ContactSnapshot
		var in FetchContactSnapshotsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchContactSnapshotsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchContactSnapshots(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Contacts
			if page == nil {
				yield(zero, errors.New("FetchContactSnapshotsAll: response has no page"))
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
				yield(zero, errors.New("FetchContactSnapshotsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchContactSnapshotsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// FetchDealSnapshots calls GET /v1/events/deals (crm.deal_snapshots.list).
//
// FetchDealSnapshots lists the deal state used to bootstrap or resynchronize
// the CRM event feed.
func (c *Client) FetchDealSnapshots(ctx context.Context, input *FetchDealSnapshotsInput, opts ...RequestOption) (*FetchDealSnapshotsOutput, error) {
	var out FetchDealSnapshotsOutput
	if err := c.callFetchDealSnapshots(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchDealSnapshots(ctx context.Context, input *FetchDealSnapshotsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/events/deals"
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

// FetchDealSnapshotsAll walks forward through every page of FetchDealSnapshots with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchDealSnapshotsAll(ctx context.Context, input *FetchDealSnapshotsInput, opts ...RequestOption) iter.Seq2[DealSnapshot, error] {
	return func(yield func(DealSnapshot, error) bool) {
		var zero DealSnapshot
		var in FetchDealSnapshotsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchDealSnapshotsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchDealSnapshots(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Deals
			if page == nil {
				yield(zero, errors.New("FetchDealSnapshotsAll: response has no page"))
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
				yield(zero, errors.New("FetchDealSnapshotsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchDealSnapshotsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}
