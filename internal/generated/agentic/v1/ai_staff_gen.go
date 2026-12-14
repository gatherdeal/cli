// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:ca46ed959d6fcf8755c1b905bb725335b5becf2dd2a44cb04e346167748abd21.
package agenticv1

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// ListAIStaff calls GET /v1/ai-staff (agentic.ai_staff.list).
//
// ListAIStaff lists AI agents in the organization by their staff identities.
func (c *Client) ListAIStaff(ctx context.Context, input *ListAIStaffInput, opts ...RequestOption) (*ListAIStaffOutput, error) {
	var out ListAIStaffOutput
	if err := c.callListAIStaff(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListAIStaff(ctx context.Context, input *ListAIStaffInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/ai-staff"
	q := url.Values{}
	if input != nil {
		if input.OnDuty != nil {
			q.Set("on_duty", strconv.FormatBool(*input.OnDuty))
		}
		if input.SearchTerm != "" {
			q.Set("q", input.SearchTerm)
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
		if input.Filter != nil {
			filterJSON, err := json.Marshal(input.Filter)
			if err != nil {
				return fmt.Errorf("encode query parameter %q: %w", "filter", err)
			}
			q.Set("filter", base64.RawURLEncoding.EncodeToString(filterJSON))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListAIStaffAll walks forward through every page of ListAIStaff with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListAIStaffAll(ctx context.Context, input *ListAIStaffInput, opts ...RequestOption) iter.Seq2[AgentStaff, error] {
	return func(yield func(AgentStaff, error) bool) {
		var zero AgentStaff
		var in ListAIStaffInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListAIStaffAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListAIStaff(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Staff
			if page.Data == nil {
				yield(zero, errors.New("ListAIStaffAll: response has no page"))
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
				yield(zero, errors.New("ListAIStaffAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListAIStaffAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// FetchAIStaff calls GET /v1/ai-staff/:id (agentic.ai_staff.get).
//
// FetchAIStaff gets an AI agent by its staff ID.
func (c *Client) FetchAIStaff(ctx context.Context, input *FetchAIStaffInput, opts ...RequestOption) (*AIStaffOutput, error) {
	var out AIStaffOutput
	if err := c.callFetchAIStaff(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchAIStaff(ctx context.Context, input *FetchAIStaffInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchAIStaff: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/ai-staff/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}
