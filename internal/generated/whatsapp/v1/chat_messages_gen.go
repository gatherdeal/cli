// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:2bd1425587d878969046b31c1df9ea035ae639a3f8b17daaeabbfe3efe6ccf2a.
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
