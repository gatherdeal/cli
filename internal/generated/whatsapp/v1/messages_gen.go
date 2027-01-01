// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:6af3be4a96d07edb2f14b41306ada5664900c628b479302c1810528c0f3f87c3.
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
	"time"
)

// PreviewSender calls POST /v1/agents/:agent_id/preview-sender (whatsapp.messages.preview_sender).
//
// PreviewSender returns the eligible sender and selected outlet for a send
// confirmation.
func (c *Client) PreviewSender(ctx context.Context, input *PreviewSenderInput, opts ...RequestOption) (*PreviewSenderOutput, error) {
	var out PreviewSenderOutput
	if err := c.callPreviewSender(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPreviewSender(ctx context.Context, input *PreviewSenderInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PreviewSender: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agents/%s/preview-sender", url.PathEscape(input.AgentID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// SendAgentText calls POST /v1/agents/:agent_id/send-text (whatsapp.messages.send_text).
//
// Queues one WhatsApp text message from the selected agent. Confirm the sender,
// recipient and exact message before sending.
func (c *Client) SendAgentText(ctx context.Context, input *SendAgentTextInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callSendAgentText(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callSendAgentText(ctx context.Context, input *SendAgentTextInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("SendAgentText: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agents/%s/send-text", url.PathEscape(input.AgentID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// FetchMessages calls GET /v1/messages (whatsapp.messages.list).
//
// FetchMessages lists outbound WhatsApp message records visible to the caller,
// including pending and failed sends. Use when reviewing outbound messages by
// agent, recipient, status or creation time.
func (c *Client) FetchMessages(ctx context.Context, input *FetchMessagesInput, opts ...RequestOption) (*FetchMessagesOutput, error) {
	var out FetchMessagesOutput
	if err := c.callFetchMessages(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchMessages(ctx context.Context, input *FetchMessagesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/messages"
	q := url.Values{}
	if input != nil {
		if input.OutletID != nil {
			q.Set("outlet_id", *input.OutletID)
		}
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
		if input.AgentID != "" {
			q.Set("agent_id", input.AgentID)
		}
		if input.Status != "" {
			q.Set("status", string(input.Status))
		}
		if input.To != "" {
			q.Set("to", input.To)
		}
		if input.From != "" {
			q.Set("from", input.From)
		}
		if input.CreateAtGTE != nil && !input.CreateAtGTE.IsZero() {
			q.Set("create_at[gte]", input.CreateAtGTE.Format(time.RFC3339Nano))
		}
		if input.CreateAtLTE != nil && !input.CreateAtLTE.IsZero() {
			q.Set("create_at[lte]", input.CreateAtLTE.Format(time.RFC3339Nano))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchMessagesAll walks forward through every page of FetchMessages with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchMessagesAll(ctx context.Context, input *FetchMessagesInput, opts ...RequestOption) iter.Seq2[Message, error] {
	return func(yield func(Message, error) bool) {
		var zero Message
		var in FetchMessagesInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchMessagesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchMessages(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Messages
			if page.Data == nil {
				yield(zero, errors.New("FetchMessagesAll: response has no page"))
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
				yield(zero, errors.New("FetchMessagesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchMessagesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateMessage calls POST /v1/messages (whatsapp.messages.create).
//
// Submits a WhatsApp text, template, image, video, voice note or document
// message, reply, reaction, edit, or revocation for delivery to one recipient
// or chat and returns the outbound message record with its ID. Use when sending
// or replying to a message, reacting to a message, or editing or revoking a
// message sent by the agent.
func (c *Client) CreateMessage(ctx context.Context, input *CreateMessageInput, opts ...RequestOption) (*CreateMessageOutput, error) {
	var out CreateMessageOutput
	if err := c.callCreateMessage(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateMessage(ctx context.Context, input *CreateMessageInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/messages"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// FetchMessage calls GET /v1/messages/:message_id (whatsapp.messages.get).
//
// FetchMessage retrieves one outbound WhatsApp message record by ID. Use when
// checking the status or details of a known message.
func (c *Client) FetchMessage(ctx context.Context, input *FetchMessageInput, opts ...RequestOption) (*FetchMessageOutput, error) {
	var out FetchMessageOutput
	if err := c.callFetchMessage(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchMessage(ctx context.Context, input *FetchMessageInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchMessage: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/messages/%s", url.PathEscape(input.MessageID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}
