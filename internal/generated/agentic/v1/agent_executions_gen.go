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

// ListAgentExecutions calls GET /v1/agent-executions (agentic.agent_executions.list).
//
// ListAgentExecutions lists agent runs in accessible outlets. Use the filters
// to find runs by session, status, or source.
func (c *Client) ListAgentExecutions(ctx context.Context, input *ListAgentExecutionsInput, opts ...RequestOption) (*ListAgentExecutionsOutput, error) {
	var out ListAgentExecutionsOutput
	if err := c.callListAgentExecutions(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListAgentExecutions(ctx context.Context, input *ListAgentExecutionsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agent-executions"
	q := url.Values{}
	if input != nil {
		if input.RunGroup != "" {
			q.Set("run_group", input.RunGroup)
		}
		if input.ChangesetID != "" {
			q.Set("changeset_id", input.ChangesetID)
		}
		if input.SessionID != "" {
			q.Set("session_id", input.SessionID)
		}
		if input.FinishReason != "" {
			q.Set("finish_reason", input.FinishReason)
		}
		if input.AgentKey != "" {
			q.Set("agent_key", input.AgentKey)
		}
		if input.Kind != "" {
			q.Set("kind", string(input.Kind))
		}
		if input.Status != "" {
			q.Set("status", string(input.Status))
		}
		if input.SourceKind != "" {
			q.Set("source_kind", string(input.SourceKind))
		}
		if input.SourceChatID != "" {
			q.Set("source_chat_id", input.SourceChatID)
		}
		if input.SourceChannelID != "" {
			q.Set("source_channel_id", input.SourceChannelID)
		}
		if input.SourceStaffID != "" {
			q.Set("source_staff_id", input.SourceStaffID)
		}
		if input.SourceRef != "" {
			q.Set("source_ref", input.SourceRef)
		}
		if input.SubjectKind != "" {
			q.Set("subject_kind", input.SubjectKind)
		}
		if input.CreateAtGTE != nil && !input.CreateAtGTE.IsZero() {
			q.Set("create_at[gte]", input.CreateAtGTE.Format(time.RFC3339Nano))
		}
		if input.CreateAtLT != nil && !input.CreateAtLT.IsZero() {
			q.Set("create_at[lt]", input.CreateAtLT.Format(time.RFC3339Nano))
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

// ListAgentExecutionsAll walks forward through every page of ListAgentExecutions with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListAgentExecutionsAll(ctx context.Context, input *ListAgentExecutionsInput, opts ...RequestOption) iter.Seq2[AgentExecution, error] {
	return func(yield func(AgentExecution, error) bool) {
		var zero AgentExecution
		var in ListAgentExecutionsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListAgentExecutionsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListAgentExecutions(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Executions
			if page.Data == nil {
				yield(zero, errors.New("ListAgentExecutionsAll: response has no page"))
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
				yield(zero, errors.New("ListAgentExecutionsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListAgentExecutionsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// FetchAgentExecution calls GET /v1/agent-executions/:id (agentic.agent_executions.get).
//
// FetchAgentExecution reads an agent run and optionally its latest turn.
// Conversation content requires content read access.
func (c *Client) FetchAgentExecution(ctx context.Context, input *FetchAgentExecutionInput, opts ...RequestOption) (*AgentExecutionOutput, error) {
	var out AgentExecutionOutput
	if err := c.callFetchAgentExecution(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchAgentExecution(ctx context.Context, input *FetchAgentExecutionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchAgentExecution: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-executions/%s", url.PathEscape(input.ID))
	q := url.Values{}
	{
		if input.Include != "" {
			q.Set("include", input.Include)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchAgentStep calls GET /v1/agent-executions/:id/steps/:step_id (agentic.agent_steps.get).
//
// FetchAgentStep reads an execution step. The display is included when the
// caller can read the run content.
func (c *Client) FetchAgentStep(ctx context.Context, input *FetchAgentStepInput, opts ...RequestOption) (*AgentStepOutput, error) {
	var out AgentStepOutput
	if err := c.callFetchAgentStep(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchAgentStep(ctx context.Context, input *FetchAgentStepInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchAgentStep: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-executions/%s/steps/%s", url.PathEscape(input.ID), url.PathEscape(input.StepID))
	q := url.Values{}
	{
		if input.Include != "" {
			q.Set("include", input.Include)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchAgentTrace calls GET /v1/agent-executions/:id/trace (agentic.agent_executions.trace.get).
//
// FetchAgentTrace pages through run turns or the steps of one selected turn.
// Use sort=seq for ascending sequence or sort=-seq for descending (the
// default). Conversation content requires content read access.
func (c *Client) FetchAgentTrace(ctx context.Context, input *FetchAgentTraceInput, opts ...RequestOption) (*FetchAgentTraceOutput, error) {
	var out FetchAgentTraceOutput
	if err := c.callFetchAgentTrace(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchAgentTrace(ctx context.Context, input *FetchAgentTraceInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchAgentTrace: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-executions/%s/trace", url.PathEscape(input.ID))
	q := url.Values{}
	{
		if input.Page != 0 {
			q.Set("page", strconv.FormatInt(int64(input.Page), 10))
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
		if input.PageSize != 0 {
			q.Set("limit", strconv.FormatInt(int64(input.PageSize), 10))
		}
		if input.TurnID != "" {
			q.Set("turn_id", input.TurnID)
		}
		if len(input.Include) > 0 {
			vals := make([]string, len(input.Include))
			for i, v := range input.Include {
				vals[i] = string(v)
			}
			q["include"] = vals
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
