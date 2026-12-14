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
	"time"
)

// ListAgentSessions calls GET /v1/agent-sessions (agentic.agent_sessions.list).
//
// ListAgentSessions lists agent sessions and their recent activity in
// accessible outlets.
func (c *Client) ListAgentSessions(ctx context.Context, input *ListAgentSessionsInput, opts ...RequestOption) (*ListAgentSessionsOutput, error) {
	var out ListAgentSessionsOutput
	if err := c.callListAgentSessions(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListAgentSessions(ctx context.Context, input *ListAgentSessionsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agent-sessions"
	q := url.Values{}
	if input != nil {
		if input.ContactID != "" {
			q.Set("contact_id", input.ContactID)
		}
		if input.BindingID != "" {
			q.Set("binding_id", input.BindingID)
		}
		if input.Kind != "" {
			q.Set("kind", string(input.Kind))
		}
		if input.LastActivityAtGTE != nil && !input.LastActivityAtGTE.IsZero() {
			q.Set("last_activity_at[gte]", input.LastActivityAtGTE.Format(time.RFC3339Nano))
		}
		if input.LastActivityAtLT != nil && !input.LastActivityAtLT.IsZero() {
			q.Set("last_activity_at[lt]", input.LastActivityAtLT.Format(time.RFC3339Nano))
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

// ListAgentSessionsAll walks forward through every page of ListAgentSessions with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListAgentSessionsAll(ctx context.Context, input *ListAgentSessionsInput, opts ...RequestOption) iter.Seq2[AgentSession, error] {
	return func(yield func(AgentSession, error) bool) {
		var zero AgentSession
		var in ListAgentSessionsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListAgentSessionsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListAgentSessions(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Sessions
			if page.Data == nil {
				yield(zero, errors.New("ListAgentSessionsAll: response has no page"))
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
				yield(zero, errors.New("ListAgentSessionsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListAgentSessionsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}
