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

// ListEntryRevisions calls GET /v1/knowledge-entries/:id/revisions (agentic.knowledge_entry_revisions.list).
//
// ListEntryRevisions list the saved revisions of an entry in descending
// revision order.
func (c *Client) ListEntryRevisions(ctx context.Context, input *ListEntryRevisionsInput, opts ...RequestOption) (*ListEntryRevisionsOutput, error) {
	var out ListEntryRevisionsOutput
	if err := c.callListEntryRevisions(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListEntryRevisions(ctx context.Context, input *ListEntryRevisionsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("ListEntryRevisions: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s/revisions", url.PathEscape(input.ID))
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

// ListEntryRevisionsAll walks forward through every page of ListEntryRevisions with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListEntryRevisionsAll(ctx context.Context, input *ListEntryRevisionsInput, opts ...RequestOption) iter.Seq2[KnowledgeRevisionBrief, error] {
	return func(yield func(KnowledgeRevisionBrief, error) bool) {
		var zero KnowledgeRevisionBrief
		var in ListEntryRevisionsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListEntryRevisionsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListEntryRevisions(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Revisions
			if page.Data == nil {
				yield(zero, errors.New("ListEntryRevisionsAll: response has no page"))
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
				yield(zero, errors.New("ListEntryRevisionsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListEntryRevisionsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// FetchEntryRevision calls GET /v1/knowledge-entries/:id/revisions/:revision_id (agentic.knowledge_entry_revisions.get).
//
// FetchEntryRevision get the content of a saved revision belonging to this
// entry.
func (c *Client) FetchEntryRevision(ctx context.Context, input *FetchEntryRevisionInput, opts ...RequestOption) (*FetchEntryRevisionOutput, error) {
	var out FetchEntryRevisionOutput
	if err := c.callFetchEntryRevision(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchEntryRevision(ctx context.Context, input *FetchEntryRevisionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchEntryRevision: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s/revisions/%s", url.PathEscape(input.ID), url.PathEscape(input.RevisionID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// RestoreEntryRevision calls POST /v1/knowledge-entries/:id/revisions/:revision_id/restore (agentic.knowledge_entry_revisions.restore).
//
// RestoreEntryRevision copy a saved revision forward as the entry’s new draft.
func (c *Client) RestoreEntryRevision(ctx context.Context, input *RestoreEntryRevisionInput, opts ...RequestOption) (*KnowledgeHeadOutput, error) {
	var out KnowledgeHeadOutput
	if err := c.callRestoreEntryRevision(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callRestoreEntryRevision(ctx context.Context, input *RestoreEntryRevisionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("RestoreEntryRevision: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/knowledge-entries/%s/revisions/%s/restore", url.PathEscape(input.ID), url.PathEscape(input.RevisionID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}
