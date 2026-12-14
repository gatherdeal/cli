// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:ca46ed959d6fcf8755c1b905bb725335b5becf2dd2a44cb04e346167748abd21.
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

// ListKnowledgeEntries calls GET /v1/knowledge-entries (agentic.knowledge_entries.list).
//
// ListKnowledgeEntries list entry summaries and their current revision tokens.
func (c *Client) ListKnowledgeEntries(ctx context.Context, input *ListKnowledgeEntriesInput, opts ...RequestOption) (*ListKnowledgeEntriesOutput, error) {
	var out ListKnowledgeEntriesOutput
	if err := c.callListKnowledgeEntries(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListKnowledgeEntries(ctx context.Context, input *ListKnowledgeEntriesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/knowledge-entries"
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
		if input.SearchTerm != "" {
			q.Set("q", input.SearchTerm)
		}
		if input.GroupID != nil {
			q.Set("group_id", *input.GroupID)
		}
		if input.Category != "" {
			q.Set("category", string(input.Category))
		}
		if input.ContentType != "" {
			q.Set("content_type", string(input.ContentType))
		}
		if input.State != "" {
			q.Set("state", string(input.State))
		}
		if input.Lang != "" {
			q.Set("lang", string(input.Lang))
		}
		if input.TopicID != nil {
			q.Set("topic_id", *input.TopicID)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListKnowledgeEntriesAll walks forward through every page of ListKnowledgeEntries with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListKnowledgeEntriesAll(ctx context.Context, input *ListKnowledgeEntriesInput, opts ...RequestOption) iter.Seq2[KnowledgeEntryBrief, error] {
	return func(yield func(KnowledgeEntryBrief, error) bool) {
		var zero KnowledgeEntryBrief
		var in ListKnowledgeEntriesInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListKnowledgeEntriesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListKnowledgeEntries(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Entries
			if page.Data == nil {
				yield(zero, errors.New("ListKnowledgeEntriesAll: response has no page"))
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
				yield(zero, errors.New("ListKnowledgeEntriesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListKnowledgeEntriesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateKnowledgeEntry calls POST /v1/knowledge-entries (agentic.knowledge_entries.create).
//
// Create a knowledge entry and its first draft revision.
func (c *Client) CreateKnowledgeEntry(ctx context.Context, input *CreateKnowledgeEntryInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateKnowledgeEntry(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateKnowledgeEntry(ctx context.Context, input *CreateKnowledgeEntryInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/knowledge-entries"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// DeleteKnowledgeEntry calls DELETE /v1/knowledge-entries/:id (agentic.knowledge_entries.delete).
//
// DeleteKnowledgeEntry soft-delete the entry and withdraw its published
// content.
func (c *Client) DeleteKnowledgeEntry(ctx context.Context, input *DeleteKnowledgeEntryInput, opts ...RequestOption) error {
	return c.callDeleteKnowledgeEntry(ctx, input, nil, nil, opts)
}

func (c *Client) callDeleteKnowledgeEntry(ctx context.Context, input *DeleteKnowledgeEntryInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("DeleteKnowledgeEntry: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodDelete, path, nil, nil, out, raw, opts)
}

// FetchKnowledgeEntry calls GET /v1/knowledge-entries/:id (agentic.knowledge_entries.get).
//
// FetchKnowledgeEntry get an entry with its current draft content and
// publication state.
func (c *Client) FetchKnowledgeEntry(ctx context.Context, input *FetchKnowledgeEntryInput, opts ...RequestOption) (*FetchKnowledgeEntryOutput, error) {
	var out FetchKnowledgeEntryOutput
	if err := c.callFetchKnowledgeEntry(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchKnowledgeEntry(ctx context.Context, input *FetchKnowledgeEntryInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchKnowledgeEntry: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// UpdateKnowledgeEntry calls PATCH /v1/knowledge-entries/:id (agentic.knowledge_entries.update).
//
// UpdateKnowledgeEntry save a draft revision when If-Match matches the entry’s
// revision.
func (c *Client) UpdateKnowledgeEntry(ctx context.Context, input *UpdateKnowledgeEntryInput, opts ...RequestOption) (*KnowledgeHeadOutput, error) {
	var out KnowledgeHeadOutput
	if err := c.callUpdateKnowledgeEntry(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callUpdateKnowledgeEntry(ctx context.Context, input *UpdateKnowledgeEntryInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UpdateKnowledgeEntry: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}

// PublishKnowledgeEntry calls POST /v1/knowledge-entries/:id/publish (agentic.knowledge_entries.publish).
//
// Publish the draft named by If-Match using organization credits. Retry with
// the same Idempotency-Key to retrieve the original publication.
func (c *Client) PublishKnowledgeEntry(ctx context.Context, input *PublishKnowledgeEntryInput, opts ...RequestOption) (*KnowledgePublicationReceipt, error) {
	var out KnowledgePublicationReceipt
	if err := c.callPublishKnowledgeEntry(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPublishKnowledgeEntry(ctx context.Context, input *PublishKnowledgeEntryInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("PublishKnowledgeEntry: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s/publish", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// ReindexKnowledgeEntry calls POST /v1/knowledge-entries/:id/reindex (agentic.knowledge_entries.reindex).
//
// Reindex the live revision using organization credits. Retry with the same
// Idempotency-Key to poll the original publication.
func (c *Client) ReindexKnowledgeEntry(ctx context.Context, input *ReindexKnowledgeEntryInput, opts ...RequestOption) (*KnowledgePublicationReceipt, error) {
	var out KnowledgePublicationReceipt
	if err := c.callReindexKnowledgeEntry(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callReindexKnowledgeEntry(ctx context.Context, input *ReindexKnowledgeEntryInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("ReindexKnowledgeEntry: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s/reindex", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// UnpublishKnowledgeEntry calls POST /v1/knowledge-entries/:id/unpublish (agentic.knowledge_entries.unpublish).
//
// UnpublishKnowledgeEntry withdraws the entry from knowledge search.
func (c *Client) UnpublishKnowledgeEntry(ctx context.Context, input *UnpublishKnowledgeEntryInput, opts ...RequestOption) error {
	return c.callUnpublishKnowledgeEntry(ctx, input, nil, nil, opts)
}

func (c *Client) callUnpublishKnowledgeEntry(ctx context.Context, input *UnpublishKnowledgeEntryInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UnpublishKnowledgeEntry: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s/unpublish", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// SearchKnowledgeEntries calls POST /v1/knowledge-entries/search (agentic.knowledge_entries.search).
//
// SearchKnowledgeEntries searches published entries using organization credits.
// Each search request is billed. Retries are new requests.
func (c *Client) SearchKnowledgeEntries(ctx context.Context, input *SearchKnowledgeEntriesInput, opts ...RequestOption) (*SearchKnowledgeEntriesOutput, error) {
	var out SearchKnowledgeEntriesOutput
	if err := c.callSearchKnowledgeEntries(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callSearchKnowledgeEntries(ctx context.Context, input *SearchKnowledgeEntriesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/knowledge-entries/search"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
