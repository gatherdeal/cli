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

// FetchContactLogs calls GET /v1/contact-logs (crm.contact_logs.list).
//
// FetchContactLogs lists notes recorded for one contact. Use when reviewing
// that contact's interaction history.
func (c *Client) FetchContactLogs(ctx context.Context, input *FetchContactLogsInput, opts ...RequestOption) (*FetchContactLogsOutput, error) {
	var out FetchContactLogsOutput
	if err := c.callFetchContactLogs(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchContactLogs(ctx context.Context, input *FetchContactLogsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/contact-logs"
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
		if input.Filter != nil {
			filterJSON, err := json.Marshal(input.Filter)
			if err != nil {
				return fmt.Errorf("encode query parameter %q: %w", "filter", err)
			}
			q.Set("filter", base64.RawURLEncoding.EncodeToString(filterJSON))
		}
		if input.ContactID != "" {
			q.Set("contact_id", input.ContactID)
		}
		if input.Query != "" {
			q.Set("q", input.Query)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchContactLogsAll walks forward through every page of FetchContactLogs with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchContactLogsAll(ctx context.Context, input *FetchContactLogsInput, opts ...RequestOption) iter.Seq2[ContactLogBrief, error] {
	return func(yield func(ContactLogBrief, error) bool) {
		var zero ContactLogBrief
		var in FetchContactLogsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchContactLogsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchContactLogs(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.ContactLogs
			if page.Data == nil {
				yield(zero, errors.New("FetchContactLogsAll: response has no page"))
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
				yield(zero, errors.New("FetchContactLogsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchContactLogsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateContactLog calls POST /v1/contact-logs (crm.contact_logs.create).
//
// Creates one contact note and returns its ID. Use when recording a single
// interaction or observation about a contact.
func (c *Client) CreateContactLog(ctx context.Context, input *CreateContactLogInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateContactLog(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateContactLog(ctx context.Context, input *CreateContactLogInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contact-logs"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// BatchCreateContactLogs calls POST /v1/contact-logs/batch-create (crm.contact_logs.batch_create).
//
// Creates up to 100 contact notes in one atomic batch. Use when several contact
// notes must be saved together.
func (c *Client) BatchCreateContactLogs(ctx context.Context, input *BatchInputBatchCreateContactLogItem, opts ...RequestOption) (*BatchOutputKeyedAcknowledgment, error) {
	var out BatchOutputKeyedAcknowledgment
	if err := c.callBatchCreateContactLogs(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callBatchCreateContactLogs(ctx context.Context, input *BatchInputBatchCreateContactLogItem, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contact-logs/batch-create"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
