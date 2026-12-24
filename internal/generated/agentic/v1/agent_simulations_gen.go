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
	"time"
)

// GetPublishedSimulation calls GET /v1/agent-simulations/owned/:id/result (agentic.agent_simulations.get).
//
// GetPublishedSimulation polls an owned simulation for turn status, projected
// replies and credits. Use the execution trace to inspect individual steps.
func (c *Client) GetPublishedSimulation(ctx context.Context, input *GetPublishedSimulationInput, opts ...RequestOption) (*GetPublishedSimulationOutput, error) {
	var out GetPublishedSimulationOutput
	if err := c.callGetPublishedSimulation(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetPublishedSimulation(ctx context.Context, input *GetPublishedSimulationInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetPublishedSimulation: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-simulations/owned/%s/result", url.PathEscape(input.ID))
	q := url.Values{}
	{
		if input.TurnCursor != "" {
			q.Set("turn_cursor", input.TurnCursor)
		}
		if input.TurnID != "" {
			q.Set("turn_id", input.TurnID)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// SendPublishedSimulation calls POST /v1/agent-simulations/owned/:id/send (agentic.agent_simulations.send).
//
// Send a customer message to an existing simulation. A new turn consumes the
// organization simulation allowance and normal AI credits. Reuse the original
// Idempotency-Key to read the current turn without spending a second simulation
// turn. Use the owned simulation result to check whether credits have settled.
func (c *Client) SendPublishedSimulation(ctx context.Context, input *SendPublishedSimulationInput, opts ...RequestOption) (*PublishedSimulationOutput, error) {
	var out PublishedSimulationOutput
	if err := c.callSendPublishedSimulation(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callSendPublishedSimulation(ctx context.Context, input *SendPublishedSimulationInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("SendPublishedSimulation: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-simulations/owned/%s/send", url.PathEscape(input.ID))
	q := url.Values{}
	var body any
	{
		if input.WaitSeconds != 0 {
			q.Set("wait_seconds", strconv.FormatInt(int64(input.WaitSeconds), 10))
		}
		body = input
	}
	return c.do(ctx, http.MethodPost, path, q, body, out, raw, opts)
}

// CancelPublishedSimulation calls POST /v1/agent-simulations/owned/:id/turns/:turn_id/stop (agentic.agent_simulations.cancel_turn).
//
// Stop a pending or running turn in a simulation you started. Reuse the
// original Idempotency-Key to read the current state of the acknowledged turn.
func (c *Client) CancelPublishedSimulation(ctx context.Context, input *CancelPublishedSimulationInput, opts ...RequestOption) (*CancelPublishedSimulationOutput, error) {
	var out CancelPublishedSimulationOutput
	if err := c.callCancelPublishedSimulation(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCancelPublishedSimulation(ctx context.Context, input *CancelPublishedSimulationInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("CancelPublishedSimulation: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-simulations/owned/%s/turns/%s/stop", url.PathEscape(input.ID), url.PathEscape(input.TurnID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// ListPublishedSimulations calls GET /v1/agent-simulations/owned/runs (agentic.agent_simulations.list).
//
// ListPublishedSimulations finds past test runs when you do not have their
// execution IDs. It lists runs started with this credential in outlets you can
// read, newest first by default. Narrow the history by binding, creation time,
// changeset, or run group. To continue, pass next_cursor as after with the
// same filters and sort. Pass an item's id to agentic.agent_simulations.get for
// results or agentic.agent_executions.trace.get for turn and step details.
func (c *Client) ListPublishedSimulations(ctx context.Context, input *ListPublishedSimulationsInput, opts ...RequestOption) (*ListPublishedSimulationsOutput, error) {
	var out ListPublishedSimulationsOutput
	if err := c.callListPublishedSimulations(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListPublishedSimulations(ctx context.Context, input *ListPublishedSimulationsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agent-simulations/owned/runs"
	q := url.Values{}
	if input != nil {
		if input.BindingID != "" {
			q.Set("binding_id", input.BindingID)
		}
		if input.ChangesetID != "" {
			q.Set("changeset_id", input.ChangesetID)
		}
		if input.RunGroup != "" {
			q.Set("run_group", input.RunGroup)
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
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListPublishedSimulationsAll walks forward through every page of ListPublishedSimulations with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListPublishedSimulationsAll(ctx context.Context, input *ListPublishedSimulationsInput, opts ...RequestOption) iter.Seq2[PublishedSimulationHistoryItem, error] {
	return func(yield func(PublishedSimulationHistoryItem, error) bool) {
		var zero PublishedSimulationHistoryItem
		var in ListPublishedSimulationsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListPublishedSimulationsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListPublishedSimulations(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Simulations
			if page.Data == nil {
				yield(zero, errors.New("ListPublishedSimulationsAll: response has no page"))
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
				yield(zero, errors.New("ListPublishedSimulationsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListPublishedSimulationsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// StartPublishedSimulation calls POST /v1/agent-simulations/owned/start (agentic.agent_simulations.start).
//
// Start a simulation against live settings or a changeset revision. A new turn
// consumes the organization simulation allowance and normal AI credits. Use
// the owned result or trace to inspect it. Reuse the original Idempotency-Key
// to read the current turn without spending a second simulation turn. Use the
// owned simulation result to check whether credits have settled.
func (c *Client) StartPublishedSimulation(ctx context.Context, input *StartPublishedSimulationInput, opts ...RequestOption) (*PublishedSimulationOutput, error) {
	var out PublishedSimulationOutput
	if err := c.callStartPublishedSimulation(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callStartPublishedSimulation(ctx context.Context, input *StartPublishedSimulationInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/agent-simulations/owned/start"
	q := url.Values{}
	var body any
	if input != nil {
		if input.WaitSeconds != 0 {
			q.Set("wait_seconds", strconv.FormatInt(int64(input.WaitSeconds), 10))
		}
		body = input
	}
	return c.do(ctx, http.MethodPost, path, q, body, out, raw, opts)
}
