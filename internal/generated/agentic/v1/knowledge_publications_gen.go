// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:57e5093ed725ca5b67b796aa6cb7bc2adf38d774e8290cf1fbdfeb666aeca2c8.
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

// ListKnowledgePublications calls GET /v1/knowledge-entries/:id/publications (agentic.knowledge_publications.list).
//
// ListKnowledgePublications list publication receipts for an entry.
func (c *Client) ListKnowledgePublications(ctx context.Context, input *ListKnowledgePublicationsInput, opts ...RequestOption) (*ListKnowledgePublicationsOutput, error) {
	var out ListKnowledgePublicationsOutput
	if err := c.callListKnowledgePublications(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListKnowledgePublications(ctx context.Context, input *ListKnowledgePublicationsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("ListKnowledgePublications: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s/publications", url.PathEscape(input.ID))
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

// ListKnowledgePublicationsAll walks forward through every page of ListKnowledgePublications with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListKnowledgePublicationsAll(ctx context.Context, input *ListKnowledgePublicationsInput, opts ...RequestOption) iter.Seq2[KnowledgePublicationReceipt, error] {
	return func(yield func(KnowledgePublicationReceipt, error) bool) {
		var zero KnowledgePublicationReceipt
		var in ListKnowledgePublicationsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListKnowledgePublicationsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListKnowledgePublications(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Publications
			if page.Data == nil {
				yield(zero, errors.New("ListKnowledgePublicationsAll: response has no page"))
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
				yield(zero, errors.New("ListKnowledgePublicationsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListKnowledgePublicationsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// FetchKnowledgePublication calls GET /v1/knowledge-publications/:id (agentic.knowledge_publications.get).
//
// FetchKnowledgePublication poll the current lifecycle and timestamps of a
// publication.
func (c *Client) FetchKnowledgePublication(ctx context.Context, input *FetchKnowledgePublicationInput, opts ...RequestOption) (*KnowledgePublicationOutput, error) {
	var out KnowledgePublicationOutput
	if err := c.callFetchKnowledgePublication(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchKnowledgePublication(ctx context.Context, input *FetchKnowledgePublicationInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchKnowledgePublication: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-publications/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}
