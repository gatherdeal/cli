// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:c77ef93c75a022673f7703451051434e9d0f57ad2427c289699882b4b5afdae0.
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

// ListAgentInstructions calls GET /v1/agent-instructions (agentic.agent_instructions.list).
//
// ListAgentInstructions lists saved instruction documents across organization,
// agent, and staff scopes.
func (c *Client) ListAgentInstructions(ctx context.Context, input *ListAgentInstructionsInput, opts ...RequestOption) (*ListAgentInstructionsOutput, error) {
	var out ListAgentInstructionsOutput
	if err := c.callListAgentInstructions(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListAgentInstructions(ctx context.Context, input *ListAgentInstructionsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agent-instructions"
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

// ListAgentInstructionsAll walks forward through every page of ListAgentInstructions with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListAgentInstructionsAll(ctx context.Context, input *ListAgentInstructionsInput, opts ...RequestOption) iter.Seq2[AgentInstruction, error] {
	return func(yield func(AgentInstruction, error) bool) {
		var zero AgentInstruction
		var in ListAgentInstructionsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListAgentInstructionsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListAgentInstructions(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Instructions
			if page.Data == nil {
				yield(zero, errors.New("ListAgentInstructionsAll: response has no page"))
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
				yield(zero, errors.New("ListAgentInstructionsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListAgentInstructionsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// FetchAgentInstruction calls GET /v1/agent-instructions/:id (agentic.agent_instructions.get).
//
// FetchAgentInstruction gets a saved instruction document by ID.
func (c *Client) FetchAgentInstruction(ctx context.Context, input *FetchAgentInstructionInput, opts ...RequestOption) (*AgentInstructionOutput, error) {
	var out AgentInstructionOutput
	if err := c.callFetchAgentInstruction(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchAgentInstruction(ctx context.Context, input *FetchAgentInstructionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchAgentInstruction: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-instructions/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}
