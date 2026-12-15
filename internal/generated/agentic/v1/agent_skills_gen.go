// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:57e5093ed725ca5b67b796aa6cb7bc2adf38d774e8290cf1fbdfeb666aeca2c8.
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

// ListAgentSkills calls GET /v1/agent-skills (agentic.agent_skills.list).
//
// ListAgentSkills lists saved tenant skills and disables across organization,
// agent, and staff scopes.
func (c *Client) ListAgentSkills(ctx context.Context, input *ListAgentSkillsInput, opts ...RequestOption) (*ListAgentSkillsOutput, error) {
	var out ListAgentSkillsOutput
	if err := c.callListAgentSkills(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListAgentSkills(ctx context.Context, input *ListAgentSkillsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agent-skills"
	q := url.Values{}
	if input != nil {
		if input.Scope != "" {
			q.Set("scope", string(input.Scope))
		}
		if input.AgentKey != "" {
			q.Set("agent_key", input.AgentKey)
		}
		if input.StaffID != "" {
			q.Set("staff_id", input.StaffID)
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

// ListAgentSkillsAll walks forward through every page of ListAgentSkills with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListAgentSkillsAll(ctx context.Context, input *ListAgentSkillsInput, opts ...RequestOption) iter.Seq2[AgentLayerSkill, error] {
	return func(yield func(AgentLayerSkill, error) bool) {
		var zero AgentLayerSkill
		var in ListAgentSkillsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListAgentSkillsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListAgentSkills(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Skills
			if page.Data == nil {
				yield(zero, errors.New("ListAgentSkillsAll: response has no page"))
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
				yield(zero, errors.New("ListAgentSkillsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListAgentSkillsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// FetchAgentSkill calls GET /v1/agent-skills/:id (agentic.agent_skills.get).
//
// FetchAgentSkill gets a saved tenant skill or disable by ID.
func (c *Client) FetchAgentSkill(ctx context.Context, input *FetchAgentSkillInput, opts ...RequestOption) (*AgentSkillOutput, error) {
	var out AgentSkillOutput
	if err := c.callFetchAgentSkill(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchAgentSkill(ctx context.Context, input *FetchAgentSkillInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchAgentSkill: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-skills/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}
