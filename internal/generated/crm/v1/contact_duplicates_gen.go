// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:cf2e43e19f083b0ce1bd88c9072cae77bdfdb669c87eeddf8946678b547103ad.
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

// ListContactDuplicates calls GET /v1/contact-duplicates (crm.contact_duplicates.list).
//
// ListContactDuplicates lists open contact duplicate candidates for review.
func (c *Client) ListContactDuplicates(ctx context.Context, input *ListContactDuplicatesInput, opts ...RequestOption) (*ListContactDuplicatesOutput, error) {
	var out ListContactDuplicatesOutput
	if err := c.callListContactDuplicates(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListContactDuplicates(ctx context.Context, input *ListContactDuplicatesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/contact-duplicates"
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

// ListContactDuplicatesAll walks forward through every page of ListContactDuplicates with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListContactDuplicatesAll(ctx context.Context, input *ListContactDuplicatesInput, opts ...RequestOption) iter.Seq2[ContactDuplicate, error] {
	return func(yield func(ContactDuplicate, error) bool) {
		var zero ContactDuplicate
		var in ListContactDuplicatesInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListContactDuplicatesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListContactDuplicates(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.ContactDuplicates
			if page.Data == nil {
				yield(zero, errors.New("ListContactDuplicatesAll: response has no page"))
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
				yield(zero, errors.New("ListContactDuplicatesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListContactDuplicatesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// GetContactDuplicate calls GET /v1/contact-duplicates/:id (crm.contact_duplicates.get).
//
// GetContactDuplicate retrieves one contact duplicate candidate, resolved ones
// included.
func (c *Client) GetContactDuplicate(ctx context.Context, input *GetContactDuplicateInput, opts ...RequestOption) (*GetContactDuplicateOutput, error) {
	var out GetContactDuplicateOutput
	if err := c.callGetContactDuplicate(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetContactDuplicate(ctx context.Context, input *GetContactDuplicateInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetContactDuplicate: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contact-duplicates/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// DismissContactDuplicate calls POST /v1/contact-duplicates/:id/dismiss (crm.contact_duplicates.dismiss).
//
// Dismisses an open duplicate candidate and records the review evidence.
func (c *Client) DismissContactDuplicate(ctx context.Context, input *DismissContactDuplicateInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callDismissContactDuplicate(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callDismissContactDuplicate(ctx context.Context, input *DismissContactDuplicateInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("DismissContactDuplicate: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contact-duplicates/%s/dismiss", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
