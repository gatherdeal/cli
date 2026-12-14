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

// ListAgentBindings calls GET /v1/agent-bindings (agentic.agent_bindings.list).
//
// ListAgentBindings lists the organization’s agent bindings and their
// configured capabilities.
func (c *Client) ListAgentBindings(ctx context.Context, input *ListAgentBindingsInput, opts ...RequestOption) (*ListAgentBindingsOutput, error) {
	var out ListAgentBindingsOutput
	if err := c.callListAgentBindings(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListAgentBindings(ctx context.Context, input *ListAgentBindingsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agent-bindings"
	q := url.Values{}
	if input != nil {
		if input.AgentKey != "" {
			q.Set("agent_key", input.AgentKey)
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

// ListAgentBindingsAll walks forward through every page of ListAgentBindings with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListAgentBindingsAll(ctx context.Context, input *ListAgentBindingsInput, opts ...RequestOption) iter.Seq2[AgentBinding, error] {
	return func(yield func(AgentBinding, error) bool) {
		var zero AgentBinding
		var in ListAgentBindingsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListAgentBindingsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListAgentBindings(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Bindings
			if page.Data == nil {
				yield(zero, errors.New("ListAgentBindingsAll: response has no page"))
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
				yield(zero, errors.New("ListAgentBindingsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListAgentBindingsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// GetAgentBindingEffectiveConfig calls GET /v1/agent-bindings/:id/effective-config (agentic.agent_bindings.effective_config.get).
//
// GetAgentBindingEffectiveConfig reads the binding's effective instructions and
// skills for the live configuration or a specific changeset revision.
func (c *Client) GetAgentBindingEffectiveConfig(ctx context.Context, input *GetAgentBindingEffectiveConfigInput, opts ...RequestOption) (*GetAgentBindingEffectiveConfigOutput, error) {
	var out GetAgentBindingEffectiveConfigOutput
	if err := c.callGetAgentBindingEffectiveConfig(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetAgentBindingEffectiveConfig(ctx context.Context, input *GetAgentBindingEffectiveConfigInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetAgentBindingEffectiveConfig: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-bindings/%s/effective-config", url.PathEscape(input.ID))
	q := url.Values{}
	{
		if input.ConfigRef != "" {
			q.Set("config_ref", input.ConfigRef)
		}
		if input.ChangesetID != nil {
			q.Set("changeset_id", *input.ChangesetID)
		}
		if input.ChangesetRevision != nil {
			q.Set("changeset_revision", strconv.FormatInt(int64(*input.ChangesetRevision), 10))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
