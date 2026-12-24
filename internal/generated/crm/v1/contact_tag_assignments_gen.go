// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:069dfaca5f98e586ac3d7c9c5938d708010783796f01dc1d766f7dd1cd61189d.
package crmv1

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"net/url"
)

// BatchAddContactTagAssignments calls POST /v1/contact-tag-assignments/batch-add (crm.contact_tag_assignments.batch_add).
//
// Attaches existing, unarchived tags in one atomic batch of up to 100 distinct
// contact-and-tag pairs. Use when several assignments must be applied together.
func (c *Client) BatchAddContactTagAssignments(ctx context.Context, input *BatchInputBatchAddContactTagAssignmentItem, opts ...RequestOption) (*BatchOutputContactTagAddResult, error) {
	var out BatchOutputContactTagAddResult
	if err := c.callBatchAddContactTagAssignments(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callBatchAddContactTagAssignments(ctx context.Context, input *BatchInputBatchAddContactTagAssignmentItem, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contact-tag-assignments/batch-add"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// BatchRemoveContactTagAssignments calls POST /v1/contact-tag-assignments/batch-remove (crm.contact_tag_assignments.batch_remove).
//
// Detaches tags in one atomic batch of up to 100 distinct contact-and-tag
// pairs. Use when several assignments must be removed together.
func (c *Client) BatchRemoveContactTagAssignments(ctx context.Context, input *BatchInputBatchRemoveContactTagAssignmentItem, opts ...RequestOption) (*BatchOutputContactTagRemoveResult, error) {
	var out BatchOutputContactTagRemoveResult
	if err := c.callBatchRemoveContactTagAssignments(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callBatchRemoveContactTagAssignments(ctx context.Context, input *BatchInputBatchRemoveContactTagAssignmentItem, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contact-tag-assignments/batch-remove"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// RemoveContactTagAssignment calls DELETE /v1/contacts/:contact_id/tags/:tag_id (crm.contact_tag_assignments.remove).
//
// RemoveContactTagAssignment detaches one tag from one contact. Use when a
// single contact should no longer carry that tag.
func (c *Client) RemoveContactTagAssignment(ctx context.Context, input *RemoveContactTagAssignmentInput, opts ...RequestOption) error {
	return c.callRemoveContactTagAssignment(ctx, input, nil, nil, opts)
}

func (c *Client) callRemoveContactTagAssignment(ctx context.Context, input *RemoveContactTagAssignmentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("RemoveContactTagAssignment: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contacts/%s/tags/%s", url.PathEscape(input.ContactID), url.PathEscape(input.TagID))
	return c.do(ctx, http.MethodDelete, path, nil, nil, out, raw, opts)
}

// AddContactTagAssignment calls PUT /v1/contacts/:contact_id/tags/:tag_id (crm.contact_tag_assignments.add).
//
// AddContactTagAssignment attaches one existing, unarchived tag to one contact;
// an existing assignment is left unchanged. Use when labeling a single contact
// with a single tag.
func (c *Client) AddContactTagAssignment(ctx context.Context, input *AddContactTagAssignmentInput, opts ...RequestOption) error {
	return c.callAddContactTagAssignment(ctx, input, nil, nil, opts)
}

func (c *Client) callAddContactTagAssignment(ctx context.Context, input *AddContactTagAssignmentInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("AddContactTagAssignment: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contacts/%s/tags/%s", url.PathEscape(input.ContactID), url.PathEscape(input.TagID))
	return c.do(ctx, http.MethodPut, path, nil, nil, out, raw, opts)
}
