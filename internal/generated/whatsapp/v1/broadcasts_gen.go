// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:79ca4efb3006fcc2997eab874b5174ce62cbd99f2c55f15e7c869718f13399ed.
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

// FetchBroadcasts calls GET /v1/broadcasts (whatsapp.broadcasts.list).
//
// FetchBroadcasts lists broadcasts visible to the caller, optionally filtered
// by status. Use when finding a draft or reviewing broadcasts by delivery
// state.
func (c *Client) FetchBroadcasts(ctx context.Context, input *FetchBroadcastsInput, opts ...RequestOption) (*FetchBroadcastsOutput, error) {
	var out FetchBroadcastsOutput
	if err := c.callFetchBroadcasts(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchBroadcasts(ctx context.Context, input *FetchBroadcastsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/broadcasts"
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
		if input.Status != "" {
			q.Set("status", string(input.Status))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchBroadcastsAll walks forward through every page of FetchBroadcasts with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchBroadcastsAll(ctx context.Context, input *FetchBroadcastsInput, opts ...RequestOption) iter.Seq2[Broadcast, error] {
	return func(yield func(Broadcast, error) bool) {
		var zero Broadcast
		var in FetchBroadcastsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchBroadcastsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchBroadcasts(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Broadcasts
			if page.Data == nil {
				yield(zero, errors.New("FetchBroadcastsAll: response has no page"))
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
				yield(zero, errors.New("FetchBroadcastsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchBroadcastsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateBroadcast calls POST /v1/broadcasts (whatsapp.broadcasts.create).
//
// Creates a draft WhatsApp broadcast with the supplied message content and
// delivery settings. Use when preparing a broadcast before adding recipients
// and starting delivery.
func (c *Client) CreateBroadcast(ctx context.Context, input *CreateBroadcastInput, opts ...RequestOption) (*BroadcastOutput, error) {
	var out BroadcastOutput
	if err := c.callCreateBroadcast(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateBroadcast(ctx context.Context, input *CreateBroadcastInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/broadcasts"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// BroadcastPath calls GET /v1/broadcasts/:broadcast_id (whatsapp.broadcasts.get).
//
// BroadcastPath retrieves a broadcast by ID with its configuration, status,
// and recipient counts. Use when checking the settings or delivery progress of
// a known broadcast.
func (c *Client) BroadcastPath(ctx context.Context, input *BroadcastPathInput, opts ...RequestOption) (*BroadcastOutput, error) {
	var out BroadcastOutput
	if err := c.callBroadcastPath(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callBroadcastPath(ctx context.Context, input *BroadcastPathInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("BroadcastPath: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcasts/%s", url.PathEscape(input.BroadcastID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// UpdateBroadcast calls PATCH /v1/broadcasts/:broadcast_id (whatsapp.broadcasts.update).
//
// UpdateBroadcast updates the supplied settings of a draft broadcast and
// returns the updated broadcast. Use when changing content, sender agents,
// or delivery settings before sending starts.
func (c *Client) UpdateBroadcast(ctx context.Context, input *UpdateBroadcastInput, opts ...RequestOption) (*BroadcastOutput, error) {
	var out BroadcastOutput
	if err := c.callUpdateBroadcast(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callUpdateBroadcast(ctx context.Context, input *UpdateBroadcastInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UpdateBroadcast: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcasts/%s", url.PathEscape(input.BroadcastID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}

// CancelBroadcast calls POST /v1/broadcasts/:broadcast_id/cancel (whatsapp.broadcasts.cancel).
//
// CancelBroadcast cancels a broadcast, cancels pending recipients, and recalls
// sends still waiting to be handed to WhatsApp. Use when ending a broadcast
// early or discarding a draft.
func (c *Client) CancelBroadcast(ctx context.Context, input *CancelBroadcastInput, opts ...RequestOption) (*BroadcastOutput, error) {
	var out BroadcastOutput
	if err := c.callCancelBroadcast(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCancelBroadcast(ctx context.Context, input *CancelBroadcastInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("CancelBroadcast: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcasts/%s/cancel", url.PathEscape(input.BroadcastID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// PauseBroadcast calls POST /v1/broadcasts/:broadcast_id/pause (whatsapp.broadcasts.pause).
//
// PauseBroadcast pauses a scheduled or running broadcast and recalls sends
// still waiting to be handed to WhatsApp. Use when temporarily suspending
// broadcast delivery while allowing in-flight sends to finish.
func (c *Client) PauseBroadcast(ctx context.Context, input *PauseBroadcastInput, opts ...RequestOption) (*BroadcastOutput, error) {
	var out BroadcastOutput
	if err := c.callPauseBroadcast(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPauseBroadcast(ctx context.Context, input *PauseBroadcastInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PauseBroadcast: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcasts/%s/pause", url.PathEscape(input.BroadcastID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// FetchBroadcastRecipients calls GET /v1/broadcasts/:broadcast_id/recipients (whatsapp.broadcasts.recipients.list).
//
// FetchBroadcastRecipients lists recipients of a broadcast with optional
// filters for status, sender agent, and phone number. Use when checking who is
// included or how delivery is progressing for specific recipients.
func (c *Client) FetchBroadcastRecipients(ctx context.Context, input *FetchBroadcastRecipientsInput, opts ...RequestOption) (*FetchBroadcastRecipientsOutput, error) {
	var out FetchBroadcastRecipientsOutput
	if err := c.callFetchBroadcastRecipients(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchBroadcastRecipients(ctx context.Context, input *FetchBroadcastRecipientsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchBroadcastRecipients: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcasts/%s/recipients", url.PathEscape(input.BroadcastID))
	q := url.Values{}
	{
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
		if input.Status != "" {
			q.Set("status", string(input.Status))
		}
		if input.AgentID != "" {
			q.Set("agent_id", input.AgentID)
		}
		if input.To != "" {
			q.Set("to", input.To)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchBroadcastRecipientsAll walks forward through every page of FetchBroadcastRecipients with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchBroadcastRecipientsAll(ctx context.Context, input *FetchBroadcastRecipientsInput, opts ...RequestOption) iter.Seq2[BroadcastRecipient, error] {
	return func(yield func(BroadcastRecipient, error) bool) {
		var zero BroadcastRecipient
		var in FetchBroadcastRecipientsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchBroadcastRecipientsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchBroadcastRecipients(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Recipients
			if page.Data == nil {
				yield(zero, errors.New("FetchBroadcastRecipientsAll: response has no page"))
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
				yield(zero, errors.New("FetchBroadcastRecipientsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchBroadcastRecipientsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// AddBroadcastRecipients calls POST /v1/broadcasts/:broadcast_id/recipients (whatsapp.broadcasts.recipients.add).
//
// Adds recipients to a draft broadcast and returns counts of additions and
// skipped duplicates. Use when building the recipient list before the broadcast
// starts.
func (c *Client) AddBroadcastRecipients(ctx context.Context, input *AddBroadcastRecipientsInput, opts ...RequestOption) (*AddBroadcastRecipientsOutput, error) {
	var out AddBroadcastRecipientsOutput
	if err := c.callAddBroadcastRecipients(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callAddBroadcastRecipients(ctx context.Context, input *AddBroadcastRecipientsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("AddBroadcastRecipients: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcasts/%s/recipients", url.PathEscape(input.BroadcastID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// DeleteBroadcastRecipient calls DELETE /v1/broadcasts/:broadcast_id/recipients/:recipient_id (whatsapp.broadcasts.recipients.remove).
//
// DeleteBroadcastRecipient removes a recipient from a draft broadcast. Use when
// taking a recipient off the list before the broadcast starts.
func (c *Client) DeleteBroadcastRecipient(ctx context.Context, input *DeleteBroadcastRecipientInput, opts ...RequestOption) error {
	return c.callDeleteBroadcastRecipient(ctx, input, nil, nil, opts)
}

func (c *Client) callDeleteBroadcastRecipient(ctx context.Context, input *DeleteBroadcastRecipientInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("DeleteBroadcastRecipient: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcasts/%s/recipients/%s", url.PathEscape(input.BroadcastID), url.PathEscape(input.RecipientID))
	return c.do(ctx, http.MethodDelete, path, nil, nil, out, raw, opts)
}

// ResumeBroadcast calls POST /v1/broadcasts/:broadcast_id/resume (whatsapp.broadcasts.resume).
//
// Returns a paused broadcast to scheduled or running status and marks
// unavailable senders as lost. Use when continuing delivery after a broadcast
// has been paused.
func (c *Client) ResumeBroadcast(ctx context.Context, input *ResumeBroadcastInput, opts ...RequestOption) (*BroadcastOutput, error) {
	var out BroadcastOutput
	if err := c.callResumeBroadcast(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callResumeBroadcast(ctx context.Context, input *ResumeBroadcastInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("ResumeBroadcast: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcasts/%s/resume", url.PathEscape(input.BroadcastID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// StartBroadcast calls POST /v1/broadcasts/:broadcast_id/start (whatsapp.broadcasts.start).
//
// StartBroadcast moves a draft broadcast to scheduled or running status and
// locks its content, senders, and recipient list. Use when starting delivery
// for a broadcast with its content, senders, and recipients ready.
func (c *Client) StartBroadcast(ctx context.Context, input *StartBroadcastInput, opts ...RequestOption) (*BroadcastOutput, error) {
	var out BroadcastOutput
	if err := c.callStartBroadcast(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callStartBroadcast(ctx context.Context, input *StartBroadcastInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("StartBroadcast: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/broadcasts/%s/start", url.PathEscape(input.BroadcastID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}
