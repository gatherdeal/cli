// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:4baf7e24599b45866f9aadb06d26d9245afef957f8794ca7d09906323d92035c.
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

// ListContactMerges calls GET /v1/contact-merges (crm.contact_merges.list).
//
// ListContactMerges lists contact merges and their participant
// acknowledgements.
func (c *Client) ListContactMerges(ctx context.Context, input *ListContactMergesInput, opts ...RequestOption) (*ListContactMergesOutput, error) {
	var out ListContactMergesOutput
	if err := c.callListContactMerges(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListContactMerges(ctx context.Context, input *ListContactMergesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/contact-merges"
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
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListContactMergesAll walks forward through every page of ListContactMerges with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListContactMergesAll(ctx context.Context, input *ListContactMergesInput, opts ...RequestOption) iter.Seq2[ContactMerge, error] {
	return func(yield func(ContactMerge, error) bool) {
		var zero ContactMerge
		var in ListContactMergesInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListContactMergesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListContactMerges(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.ContactMerges
			if page.Data == nil {
				yield(zero, errors.New("ListContactMergesAll: response has no page"))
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
				yield(zero, errors.New("ListContactMergesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListContactMergesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateContactMerge calls POST /v1/contact-merges (crm.contact_merges.create).
//
// Merges two live contacts of the same kind. Keep the linked account as
// the survivor and use share_outlet_ids for explicit outlet grants. The
// acknowledgement identifies the merge.
func (c *Client) CreateContactMerge(ctx context.Context, input *CreateContactMergeRequest, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateContactMerge(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateContactMerge(ctx context.Context, input *CreateContactMergeRequest, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contact-merges"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// FetchContactMergesByID calls GET /v1/contact-merges/:id (crm.contact_merges.get).
//
// FetchContactMergesByID retrieves one contact merge and its participant
// acknowledgements.
func (c *Client) FetchContactMergesByID(ctx context.Context, input *GetContactMergeInput, opts ...RequestOption) (*GetContactMergeOutput, error) {
	var out GetContactMergeOutput
	if err := c.callFetchContactMergesByID(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchContactMergesByID(ctx context.Context, input *GetContactMergeInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchContactMergesByID: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contact-merges/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}
