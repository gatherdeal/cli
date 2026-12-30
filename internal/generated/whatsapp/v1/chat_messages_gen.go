// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:79ca4efb3006fcc2997eab874b5174ce62cbd99f2c55f15e7c869718f13399ed.
package whatsappv1

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// PollChatMessages calls GET /v1/chat-messages (whatsapp.chat_messages.list).
//
// PollChatMessages returns an agent's visible chat message records after a
// given revision, including updates and records marked as merged. Use when
// keeping a local copy of an agent's chat messages in sync.
func (c *Client) PollChatMessages(ctx context.Context, input *PollChatMessagesInput, opts ...RequestOption) (*PollChatMessagesOutput, error) {
	var out PollChatMessagesOutput
	if err := c.callPollChatMessages(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPollChatMessages(ctx context.Context, input *PollChatMessagesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/chat-messages"
	q := url.Values{}
	if input != nil {
		if input.AgentID != "" {
			q.Set("agent_id", input.AgentID)
		}
		if input.AfterRev != 0 {
			q.Set("after_rev", strconv.FormatInt(int64(input.AfterRev), 10))
		}
		if input.Limit != 0 {
			q.Set("limit", strconv.FormatInt(int64(input.Limit), 10))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchChatMessage calls GET /v1/chat-messages/:id (whatsapp.chat_messages.get).
//
// FetchChatMessage retrieves one WhatsApp chat message record by ID. Use when
// checking the content or details of a known chat message.
func (c *Client) FetchChatMessage(ctx context.Context, input *FetchChatMessageInput, opts ...RequestOption) (*FetchChatMessageOutput, error) {
	var out FetchChatMessageOutput
	if err := c.callFetchChatMessage(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchChatMessage(ctx context.Context, input *FetchChatMessageInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchChatMessage: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/chat-messages/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// FetchChatMessageMedia calls POST /v1/chat-messages/:message_id/fetch-media (whatsapp.chat_messages.fetch_media).
//
// Starts fetching the file of a received or sent chat message, such as a
// group's image or document, and returns its media status and, once stored,
// its file ID. Use when a chat message has media without a file ID; repeat with
// the same Idempotency-Key, or read the message, to follow it.
func (c *Client) FetchChatMessageMedia(ctx context.Context, input *FetchChatMessageMediaInput, opts ...RequestOption) (*FetchChatMessageMediaOutput, error) {
	var out FetchChatMessageMediaOutput
	if err := c.callFetchChatMessageMedia(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchChatMessageMedia(ctx context.Context, input *FetchChatMessageMediaInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("FetchChatMessageMedia: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/chat-messages/%s/fetch-media", url.PathEscape(input.MessageID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}
