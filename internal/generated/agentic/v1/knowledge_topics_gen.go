// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:c77ef93c75a022673f7703451051434e9d0f57ad2427c289699882b4b5afdae0.
package agenticv1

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

// ListKnowledgeTopics calls GET /v1/knowledge-topics (agentic.knowledge_topics.list).
//
// ListKnowledgeTopics list topics used to organize knowledge entries.
func (c *Client) ListKnowledgeTopics(ctx context.Context, input *ListKnowledgeTopicsInput, opts ...RequestOption) (*ListKnowledgeTopicsOutput, error) {
	var out ListKnowledgeTopicsOutput
	if err := c.callListKnowledgeTopics(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListKnowledgeTopics(ctx context.Context, input *ListKnowledgeTopicsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/knowledge-topics"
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

// ListKnowledgeTopicsAll walks forward through every page of ListKnowledgeTopics with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListKnowledgeTopicsAll(ctx context.Context, input *ListKnowledgeTopicsInput, opts ...RequestOption) iter.Seq2[KnowledgeTopic, error] {
	return func(yield func(KnowledgeTopic, error) bool) {
		var zero KnowledgeTopic
		var in ListKnowledgeTopicsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListKnowledgeTopicsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListKnowledgeTopics(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Topics
			if page.Data == nil {
				yield(zero, errors.New("ListKnowledgeTopicsAll: response has no page"))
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
				yield(zero, errors.New("ListKnowledgeTopicsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListKnowledgeTopicsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateKnowledgeTopic calls POST /v1/knowledge-topics (agentic.knowledge_topics.create).
//
// Create an organization knowledge topic.
func (c *Client) CreateKnowledgeTopic(ctx context.Context, input *CreateKnowledgeTopicInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateKnowledgeTopic(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateKnowledgeTopic(ctx context.Context, input *CreateKnowledgeTopicInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/knowledge-topics"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// DeleteKnowledgeTopic calls DELETE /v1/knowledge-topics/:id (agentic.knowledge_topics.delete).
//
// DeleteKnowledgeTopic removes a topic when it is unused by both draft and
// published knowledge.
func (c *Client) DeleteKnowledgeTopic(ctx context.Context, input *DeleteKnowledgeTopicInput, opts ...RequestOption) error {
	return c.callDeleteKnowledgeTopic(ctx, input, nil, nil, opts)
}

func (c *Client) callDeleteKnowledgeTopic(ctx context.Context, input *DeleteKnowledgeTopicInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("DeleteKnowledgeTopic: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-topics/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodDelete, path, nil, nil, out, raw, opts)
}

// FetchKnowledgeTopic calls GET /v1/knowledge-topics/:id (agentic.knowledge_topics.get).
//
// FetchKnowledgeTopic get a knowledge topic and its optional inventory product
// reference.
func (c *Client) FetchKnowledgeTopic(ctx context.Context, input *FetchKnowledgeTopicInput, opts ...RequestOption) (*KnowledgeTopicOutput, error) {
	var out KnowledgeTopicOutput
	if err := c.callFetchKnowledgeTopic(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchKnowledgeTopic(ctx context.Context, input *FetchKnowledgeTopicInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchKnowledgeTopic: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-topics/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// UpdateKnowledgeTopic calls PATCH /v1/knowledge-topics/:id (agentic.knowledge_topics.update).
//
// UpdateKnowledgeTopic update the supplied fields of a knowledge topic.
func (c *Client) UpdateKnowledgeTopic(ctx context.Context, input *UpdateKnowledgeTopicInput, opts ...RequestOption) error {
	return c.callUpdateKnowledgeTopic(ctx, input, nil, nil, opts)
}

func (c *Client) callUpdateKnowledgeTopic(ctx context.Context, input *UpdateKnowledgeTopicInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UpdateKnowledgeTopic: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-topics/%s", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}
