// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:ca46ed959d6fcf8755c1b905bb725335b5becf2dd2a44cb04e346167748abd21.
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

// ListPublishedChangesets calls GET /v1/agent-config-changesets (agentic.agent_changesets.list).
//
// ListPublishedChangesets lists the organization's drafted and closed
// changesets.
func (c *Client) ListPublishedChangesets(ctx context.Context, input *ListPublishedChangesetsInput, opts ...RequestOption) (*ListPublishedChangesetsOutput, error) {
	var out ListPublishedChangesetsOutput
	if err := c.callListPublishedChangesets(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListPublishedChangesets(ctx context.Context, input *ListPublishedChangesetsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agent-config-changesets"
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
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListPublishedChangesetsAll walks forward through every page of ListPublishedChangesets with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListPublishedChangesetsAll(ctx context.Context, input *ListPublishedChangesetsInput, opts ...RequestOption) iter.Seq2[PublishedChangeset, error] {
	return func(yield func(PublishedChangeset, error) bool) {
		var zero PublishedChangeset
		var in ListPublishedChangesetsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListPublishedChangesetsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListPublishedChangesets(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Changesets
			if page.Data == nil {
				yield(zero, errors.New("ListPublishedChangesetsAll: response has no page"))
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
				yield(zero, errors.New("ListPublishedChangesetsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListPublishedChangesetsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreatePublishedChangeset calls POST /v1/agent-config-changesets (agentic.agent_changesets.create).
//
// Create an open changeset. Reuse the original Idempotency-Key to retrieve its
// ID after a lost response.
func (c *Client) CreatePublishedChangeset(ctx context.Context, input *CreatePublishedChangesetInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreatePublishedChangeset(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreatePublishedChangeset(ctx context.Context, input *CreatePublishedChangesetInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/agent-config-changesets"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// GetPublishedChangeset calls GET /v1/agent-config-changesets/:id (agentic.agent_changesets.get).
//
// GetPublishedChangeset reads draft items, live target states and staleness.
func (c *Client) GetPublishedChangeset(ctx context.Context, input *GetPublishedChangesetInput, opts ...RequestOption) (*GetPublishedChangesetOutput, error) {
	var out GetPublishedChangesetOutput
	if err := c.callGetPublishedChangeset(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetPublishedChangeset(ctx context.Context, input *GetPublishedChangesetInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetPublishedChangeset: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// DiscardPublishedChangeset calls POST /v1/agent-config-changesets/:id/discard (agentic.agent_changesets.discard).
//
// DiscardPublishedChangeset closes an open draft so that new simulations can no
// longer use it.
func (c *Client) DiscardPublishedChangeset(ctx context.Context, input *DiscardPublishedChangesetInput, opts ...RequestOption) (*AgentChangesetMutationOutput, error) {
	var out AgentChangesetMutationOutput
	if err := c.callDiscardPublishedChangeset(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callDiscardPublishedChangeset(ctx context.Context, input *DiscardPublishedChangesetInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("DiscardPublishedChangeset: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/discard", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// ListPublishedChangesetItems calls GET /v1/agent-config-changesets/:id/items (agentic.agent_changesets.items.list).
//
// ListPublishedChangesetItems lists items in a changeset in item ID order.
func (c *Client) ListPublishedChangesetItems(ctx context.Context, input *ListPublishedChangesetItemsInput, opts ...RequestOption) (*ListPublishedChangesetItemsOutput, error) {
	var out ListPublishedChangesetItemsOutput
	if err := c.callListPublishedChangesetItems(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListPublishedChangesetItems(ctx context.Context, input *ListPublishedChangesetItemsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("ListPublishedChangesetItems: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/items", url.PathEscape(input.ID))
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
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListPublishedChangesetItemsAll walks forward through every page of ListPublishedChangesetItems with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListPublishedChangesetItemsAll(ctx context.Context, input *ListPublishedChangesetItemsInput, opts ...RequestOption) iter.Seq2[PublishedChangesetItem, error] {
	return func(yield func(PublishedChangesetItem, error) bool) {
		var zero PublishedChangesetItem
		var in ListPublishedChangesetItemsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListPublishedChangesetItemsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListPublishedChangesetItems(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Items
			if page.Data == nil {
				yield(zero, errors.New("ListPublishedChangesetItemsAll: response has no page"))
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
				yield(zero, errors.New("ListPublishedChangesetItemsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListPublishedChangesetItemsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// RemovePublishedChangesetItem calls DELETE /v1/agent-config-changesets/:id/items/:item_id (agentic.agent_changesets.remove_item).
//
// RemovePublishedChangesetItem removes an item from the changeset.
func (c *Client) RemovePublishedChangesetItem(ctx context.Context, input *RemovePublishedChangesetItemInput, opts ...RequestOption) error {
	return c.callRemovePublishedChangesetItem(ctx, input, nil, nil, opts)
}

func (c *Client) callRemovePublishedChangesetItem(ctx context.Context, input *RemovePublishedChangesetItemInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("RemovePublishedChangesetItem: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/items/%s", url.PathEscape(input.ID), url.PathEscape(input.ItemID))
	q := url.Values{}
	{
		if input.ExpectedRevision != 0 {
			q.Set("expected_revision", strconv.FormatInt(int64(input.ExpectedRevision), 10))
		}
	}
	return c.do(ctx, http.MethodDelete, path, q, nil, out, raw, opts)
}

// GetPublishedChangesetItem calls GET /v1/agent-config-changesets/:id/items/:item_id (agentic.agent_changesets.items.get).
//
// GetPublishedChangesetItem reads one visible item in the named changeset.
func (c *Client) GetPublishedChangesetItem(ctx context.Context, input *GetPublishedChangesetItemInput, opts ...RequestOption) (*GetPublishedChangesetItemOutput, error) {
	var out GetPublishedChangesetItemOutput
	if err := c.callGetPublishedChangesetItem(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetPublishedChangesetItem(ctx context.Context, input *GetPublishedChangesetItemInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetPublishedChangesetItem: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/items/%s", url.PathEscape(input.ID), url.PathEscape(input.ItemID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// PutPublishedChangesetInstruction calls PUT /v1/agent-config-changesets/:id/items/instruction (agentic.agent_changesets.put_instruction).
//
// PutPublishedChangesetInstruction replaces the instruction layer in an open
// draft.
func (c *Client) PutPublishedChangesetInstruction(ctx context.Context, input *PutPublishedChangesetInstructionInput, opts ...RequestOption) (*AgentChangesetLayerMutationOutput, error) {
	var out AgentChangesetLayerMutationOutput
	if err := c.callPutPublishedChangesetInstruction(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPutPublishedChangesetInstruction(ctx context.Context, input *PutPublishedChangesetInstructionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PutPublishedChangesetInstruction: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/items/instruction", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPut, path, nil, body, out, raw, opts)
}

// PutPublishedChangesetKnowledge calls PUT /v1/agent-config-changesets/:id/items/knowledge-entry (agentic.agent_changesets.put_knowledge_entry).
//
// PutPublishedChangesetKnowledge pins an existing knowledge revision or saves
// and pins new draft content.
func (c *Client) PutPublishedChangesetKnowledge(ctx context.Context, input *PutPublishedChangesetKnowledgeInput, opts ...RequestOption) (*AgentChangesetMutationOutput, error) {
	var out AgentChangesetMutationOutput
	if err := c.callPutPublishedChangesetKnowledge(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPutPublishedChangesetKnowledge(ctx context.Context, input *PutPublishedChangesetKnowledgeInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PutPublishedChangesetKnowledge: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/items/knowledge-entry", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPut, path, nil, body, out, raw, opts)
}

// PutPublishedChangesetSkill calls PUT /v1/agent-config-changesets/:id/items/skill (agentic.agent_changesets.put_skill).
//
// PutPublishedChangesetSkill adds a draft change to create, update, disable,
// or remove a skill.
func (c *Client) PutPublishedChangesetSkill(ctx context.Context, input *PutPublishedChangesetSkillInput, opts ...RequestOption) (*AgentChangesetLayerMutationOutput, error) {
	var out AgentChangesetLayerMutationOutput
	if err := c.callPutPublishedChangesetSkill(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPutPublishedChangesetSkill(ctx context.Context, input *PutPublishedChangesetSkillInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PutPublishedChangesetSkill: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/items/skill", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPut, path, nil, body, out, raw, opts)
}

// PreparePublishedChangeset calls POST /v1/agent-config-changesets/:id/prepare (agentic.agent_changesets.prepare).
//
// PreparePublishedChangeset prepares draft knowledge for use in simulations.
func (c *Client) PreparePublishedChangeset(ctx context.Context, input *PreparePublishedChangesetInput, opts ...RequestOption) (*PrepareAgentChangesetOutput, error) {
	var out PrepareAgentChangesetOutput
	if err := c.callPreparePublishedChangeset(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPreparePublishedChangeset(ctx context.Context, input *PreparePublishedChangesetInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PreparePublishedChangeset: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/prepare", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// PublishPublicChangeset calls POST /v1/agent-config-changesets/:id/publish (agentic.agent_changesets.publish).
//
// Publish the named draft revision. Knowledge indexing can complete
// asynchronously. Reuse the original Idempotency-Key after a lost response.
func (c *Client) PublishPublicChangeset(ctx context.Context, input *PublishPublicChangesetInput, opts ...RequestOption) (*AgentChangesetMutationOutput, error) {
	var out AgentChangesetMutationOutput
	if err := c.callPublishPublicChangeset(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPublishPublicChangeset(ctx context.Context, input *PublishPublicChangesetInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("PublishPublicChangeset: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/publish", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// ResumePublicChangeset calls POST /v1/agent-config-changesets/:id/resume-publish (agentic.agent_changesets.resume_publish).
//
// Retries failed knowledge publications for the changeset. Reuse the original
// Idempotency-Key to retrieve the same result.
func (c *Client) ResumePublicChangeset(ctx context.Context, input *ResumePublicChangesetInput, opts ...RequestOption) (*AgentChangesetMutationOutput, error) {
	var out AgentChangesetMutationOutput
	if err := c.callResumePublicChangeset(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callResumePublicChangeset(ctx context.Context, input *ResumePublicChangesetInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("ResumePublicChangeset: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/resume-publish", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// RollbackPublicChangeset calls POST /v1/agent-config-changesets/:id/rollback (agentic.agent_changesets.rollback).
//
// Create and publish an inverse changeset. Knowledge indexing can complete
// asynchronously. A drifted target leaves the returned inverse changeset open.
func (c *Client) RollbackPublicChangeset(ctx context.Context, input *RollbackPublicChangesetInput, opts ...RequestOption) (*RollbackAgentChangesetOutput, error) {
	var out RollbackAgentChangesetOutput
	if err := c.callRollbackPublicChangeset(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callRollbackPublicChangeset(ctx context.Context, input *RollbackPublicChangesetInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("RollbackPublicChangeset: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/agent-config-changesets/%s/rollback", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}
