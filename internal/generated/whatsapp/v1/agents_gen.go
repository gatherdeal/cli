// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:2bd1425587d878969046b31c1df9ea035ae639a3f8b17daaeabbfe3efe6ccf2a.
package whatsappv1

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

// FetchAgents calls GET /v1/agents (whatsapp.agents.list).
//
// FetchAgents lists WhatsApp agents visible to the caller with their connection
// status. Search by name, description, partial phone number or exact agent
// UUID.
func (c *Client) FetchAgents(ctx context.Context, input *FetchAgentsInput, opts ...RequestOption) (*FetchAgentsOutput, error) {
	var out FetchAgentsOutput
	if err := c.callFetchAgents(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchAgents(ctx context.Context, input *FetchAgentsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agents"
	q := url.Values{}
	if input != nil {
		if input.OutletID != nil {
			q.Set("outlet_id", *input.OutletID)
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
		if input.SearchTerm != "" {
			q.Set("q", input.SearchTerm)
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

// FetchAgentsAll walks forward through every page of FetchAgents with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchAgentsAll(ctx context.Context, input *FetchAgentsInput, opts ...RequestOption) iter.Seq2[Agent, error] {
	return func(yield func(Agent, error) bool) {
		var zero Agent
		var in FetchAgentsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchAgentsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchAgents(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Agents
			if page.Data == nil {
				yield(zero, errors.New("FetchAgentsAll: response has no page"))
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
				yield(zero, errors.New("FetchAgentsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchAgentsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateAgent calls POST /v1/agents (whatsapp.agents.create).
//
// Creates a WhatsApp agent for the specified outlet and starts its pairing
// process. Use when setting up a new WhatsApp connection for an outlet.
func (c *Client) CreateAgent(ctx context.Context, input *CreateAgentInput, opts ...RequestOption) (*CreateAgentOutput, error) {
	var out CreateAgentOutput
	if err := c.callCreateAgent(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateAgent(ctx context.Context, input *CreateAgentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/agents"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// DeleteAgent calls DELETE /v1/agents/:agent_id (whatsapp.agents.delete).
//
// DeleteAgent deletes a WhatsApp agent by ID and initiates background logout if
// its account is still linked. Use when retiring an agent and disconnecting its
// WhatsApp account.
func (c *Client) DeleteAgent(ctx context.Context, input *DeleteAgentInput, opts ...RequestOption) (*DeleteAgentOutput, error) {
	var out DeleteAgentOutput
	if err := c.callDeleteAgent(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callDeleteAgent(ctx context.Context, input *DeleteAgentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("DeleteAgent: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agents/%s", url.PathEscape(input.AgentID))
	return c.do(ctx, http.MethodDelete, path, nil, nil, out, raw, opts)
}

// FetchAgent calls GET /v1/agents/:agent_id (whatsapp.agents.get).
//
// FetchAgent retrieves one WhatsApp agent by ID. Use when checking the details
// or connection status of a known agent.
func (c *Client) FetchAgent(ctx context.Context, input *FetchAgentInput, opts ...RequestOption) (*FetchAgentOutput, error) {
	var out FetchAgentOutput
	if err := c.callFetchAgent(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchAgent(ctx context.Context, input *FetchAgentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchAgent: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agents/%s", url.PathEscape(input.AgentID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// UpdateAgent calls PATCH /v1/agents/:agent_id (whatsapp.agents.update).
//
// UpdateAgent changes or clears a WhatsApp agent's outlet assignment and
// returns the updated agent. Use when reassigning an agent or removing its
// outlet assignment.
func (c *Client) UpdateAgent(ctx context.Context, input *UpdateAgentInput, opts ...RequestOption) (*UpdateAgentOutput, error) {
	var out UpdateAgentOutput
	if err := c.callUpdateAgent(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callUpdateAgent(ctx context.Context, input *UpdateAgentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UpdateAgent: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agents/%s", url.PathEscape(input.AgentID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}

// FetchAgentPairing calls GET /v1/agents/:agent_id/pairing (whatsapp.agents.pairing.get).
//
// FetchAgentPairing retrieves an agent's current WhatsApp pairing state,
// including a QR code or linking code when available. Use when linking a
// WhatsApp account or checking whether pairing has finished.
func (c *Client) FetchAgentPairing(ctx context.Context, input *FetchAgentPairingInput, opts ...RequestOption) (*FetchAgentPairingOutput, error) {
	var out FetchAgentPairingOutput
	if err := c.callFetchAgentPairing(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchAgentPairing(ctx context.Context, input *FetchAgentPairingInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchAgentPairing: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agents/%s/pairing", url.PathEscape(input.AgentID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}
