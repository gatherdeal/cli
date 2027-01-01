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
)

// FetchChats calls GET /v1/chats (whatsapp.chats.list).
//
// FetchChats lists WhatsApp chats for a given agent that are visible to the
// caller. Use when finding a conversation associated with a known agent.
func (c *Client) FetchChats(ctx context.Context, input *FetchChatsInput, opts ...RequestOption) (*FetchChatsOutput, error) {
	var out FetchChatsOutput
	if err := c.callFetchChats(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchChats(ctx context.Context, input *FetchChatsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/chats"
	q := url.Values{}
	if input != nil {
		if input.AgentID != "" {
			q.Set("agent_id", input.AgentID)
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
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchChatsAll walks forward through every page of FetchChats with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchChatsAll(ctx context.Context, input *FetchChatsInput, opts ...RequestOption) iter.Seq2[Chat, error] {
	return func(yield func(Chat, error) bool) {
		var zero Chat
		var in FetchChatsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchChatsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchChats(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Chats
			if page.Data == nil {
				yield(zero, errors.New("FetchChatsAll: response has no page"))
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
				yield(zero, errors.New("FetchChatsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchChatsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// ChatPath calls GET /v1/chats/:chat_id (whatsapp.chats.get).
//
// ChatPath retrieves one WhatsApp chat by ID. Use when checking the details of
// a known conversation.
func (c *Client) ChatPath(ctx context.Context, input *ChatPathInput, opts ...RequestOption) (*FetchChatOutput, error) {
	var out FetchChatOutput
	if err := c.callChatPath(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callChatPath(ctx context.Context, input *ChatPathInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("ChatPath: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/chats/%s", url.PathEscape(input.ChatID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// FetchChatMembers calls GET /v1/chats/:chat_id/members (whatsapp.chats.members.list).
//
// FetchChatMembers lists members visible to the caller in one WhatsApp chat.
// Use when reviewing the group membership of a known conversation.
func (c *Client) FetchChatMembers(ctx context.Context, input *FetchChatMembersInput, opts ...RequestOption) (*FetchChatMembersOutput, error) {
	var out FetchChatMembersOutput
	if err := c.callFetchChatMembers(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchChatMembers(ctx context.Context, input *FetchChatMembersInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchChatMembers: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/chats/%s/members", url.PathEscape(input.ChatID))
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
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchChatMembersAll walks forward through every page of FetchChatMembers with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchChatMembersAll(ctx context.Context, input *FetchChatMembersInput, opts ...RequestOption) iter.Seq2[ChatMember, error] {
	return func(yield func(ChatMember, error) bool) {
		var zero ChatMember
		var in FetchChatMembersInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchChatMembersAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchChatMembers(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Members
			if page.Data == nil {
				yield(zero, errors.New("FetchChatMembersAll: response has no page"))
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
				yield(zero, errors.New("FetchChatMembersAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchChatMembersAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// FetchChatMessages calls GET /v1/chats/:chat_id/messages (whatsapp.chats.messages.list).
//
// FetchChatMessages lists messages visible to the caller in one WhatsApp chat.
// Use when reviewing the message history of a known conversation.
func (c *Client) FetchChatMessages(ctx context.Context, input *FetchChatMessagesInput, opts ...RequestOption) (*FetchChatMessagesOutput, error) {
	var out FetchChatMessagesOutput
	if err := c.callFetchChatMessages(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchChatMessages(ctx context.Context, input *FetchChatMessagesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchChatMessages: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/chats/%s/messages", url.PathEscape(input.ChatID))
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
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchChatMessagesAll walks forward through every page of FetchChatMessages with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchChatMessagesAll(ctx context.Context, input *FetchChatMessagesInput, opts ...RequestOption) iter.Seq2[ChatMessage, error] {
	return func(yield func(ChatMessage, error) bool) {
		var zero ChatMessage
		var in FetchChatMessagesInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchChatMessagesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchChatMessages(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Messages
			if page.Data == nil {
				yield(zero, errors.New("FetchChatMessagesAll: response has no page"))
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
				yield(zero, errors.New("FetchChatMessagesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchChatMessagesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}
