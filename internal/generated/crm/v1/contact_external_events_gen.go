// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:5aab526b0647339988ef745cbfdfdf3bbaaffce71e5c137ab533cb2708a489e9.
package crmv1

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ListContactExternalEvents calls GET /v1/contact-external-events (crm.contact_external_events.list).
//
// ListContactExternalEvents lists events recorded for one live contact. Use
// contact_id to select the contact and occurred_at[gte] to limit the timeline.
// Results default to newest occurrence first.
func (c *Client) ListContactExternalEvents(ctx context.Context, input *ListContactExternalEventsInput, opts ...RequestOption) (*ListContactExternalEventsOutput, error) {
	var out ListContactExternalEventsOutput
	if err := c.callListContactExternalEvents(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListContactExternalEvents(ctx context.Context, input *ListContactExternalEventsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/contact-external-events"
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
		if input.ContactID != "" {
			q.Set("contact_id", input.ContactID)
		}
		if !input.OccurredAtGTE.IsZero() {
			q.Set("occurred_at[gte]", input.OccurredAtGTE.Format(time.RFC3339Nano))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListContactExternalEventsAll walks forward through every page of ListContactExternalEvents with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListContactExternalEventsAll(ctx context.Context, input *ListContactExternalEventsInput, opts ...RequestOption) iter.Seq2[ContactExternalEvent, error] {
	return func(yield func(ContactExternalEvent, error) bool) {
		var zero ContactExternalEvent
		var in ListContactExternalEventsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListContactExternalEventsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListContactExternalEvents(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.ExternalEvents
			if page.Data == nil {
				yield(zero, errors.New("ListContactExternalEventsAll: response has no page"))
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
				yield(zero, errors.New("ListContactExternalEventsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListContactExternalEventsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateContactExternalEvent calls POST /v1/contact-external-events (crm.contact_external_events.create).
//
// Records a tenant-defined contact event and returns its ID. Reuse the same
// type and external ID when retrying a source event.
func (c *Client) CreateContactExternalEvent(ctx context.Context, input *RecordContactExternalEventInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateContactExternalEvent(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateContactExternalEvent(ctx context.Context, input *RecordContactExternalEventInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contact-external-events"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
