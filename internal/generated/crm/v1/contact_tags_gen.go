// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:cf2e43e19f083b0ce1bd88c9072cae77bdfdb669c87eeddf8946678b547103ad.
package crmv1

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// FetchContactTags calls GET /v1/contact-tags (crm.contact_tags.list).
//
// FetchContactTags lists the organization's contact tag definitions. Use when
// finding existing tags and their IDs.
func (c *Client) FetchContactTags(ctx context.Context, input *FetchContactTagsInput, opts ...RequestOption) (*FetchContactTagsOutput, error) {
	var out FetchContactTagsOutput
	if err := c.callFetchContactTags(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchContactTags(ctx context.Context, input *FetchContactTagsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/contact-tags"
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
		if input.SearchTerm != "" {
			q.Set("q", input.SearchTerm)
		}
		if input.SortBy != "" {
			q.Set("sort", input.SortBy)
		}
		if input.Filter != nil {
			filterJSON, err := json.Marshal(input.Filter)
			if err != nil {
				return fmt.Errorf("encode query parameter %q: %w", "filter", err)
			}
			q.Set("filter", base64.RawURLEncoding.EncodeToString(filterJSON))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchContactTagsAll walks forward through every page of FetchContactTags with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchContactTagsAll(ctx context.Context, input *FetchContactTagsInput, opts ...RequestOption) iter.Seq2[ContactTagListBrief, error] {
	return func(yield func(ContactTagListBrief, error) bool) {
		var zero ContactTagListBrief
		var in FetchContactTagsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchContactTagsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchContactTags(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Tags
			if page.Data == nil {
				yield(zero, errors.New("FetchContactTagsAll: response has no page"))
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
				yield(zero, errors.New("FetchContactTagsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchContactTagsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateContactTag calls POST /v1/contact-tags (crm.contact_tags.create).
//
// Creates one contact tag definition and returns its ID. Use when adding a
// reusable label to the organization's tag catalog.
func (c *Client) CreateContactTag(ctx context.Context, input *CreateContactTagInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateContactTag(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateContactTag(ctx context.Context, input *CreateContactTagInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contact-tags"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// BatchCreateContactTags calls POST /v1/contact-tags/batch-create (crm.contact_tags.batch_create).
//
// Creates up to 100 contact tag definitions in one atomic batch. Use when
// adding several reusable labels to the organization's tag catalog.
func (c *Client) BatchCreateContactTags(ctx context.Context, input *BatchInputBatchCreateContactTagItem, opts ...RequestOption) (*BatchOutputKeyedAcknowledgment, error) {
	var out BatchOutputKeyedAcknowledgment
	if err := c.callBatchCreateContactTags(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callBatchCreateContactTags(ctx context.Context, input *BatchInputBatchCreateContactTagItem, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contact-tags/batch-create"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
