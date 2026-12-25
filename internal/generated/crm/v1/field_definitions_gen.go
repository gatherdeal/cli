// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:72cba12e07da418fa989b9c44511659803becadc95bcbbad450198a51ea624c9.
package crmv1

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"net/url"
)

// CreateFieldDefinition calls POST /v1/field-definitions (crm.field_definitions.create).
//
// Creates a tenant-defined field for an object type and returns its ID.
// An object type holds at most 100 active and 300 total definitions.
func (c *Client) CreateFieldDefinition(ctx context.Context, input *CreateFieldDefinitionInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateFieldDefinition(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateFieldDefinition(ctx context.Context, input *CreateFieldDefinitionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/field-definitions"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// UpdateFieldDefinition calls PATCH /v1/field-definitions/:id (crm.field_definitions.update).
//
// UpdateFieldDefinition changes a definition's label, appends or renames a
// choice field's options, or turns requiredness or uniqueness off. Options
// cannot be removed or reordered.
func (c *Client) UpdateFieldDefinition(ctx context.Context, input *UpdateFieldDefinitionInput, opts ...RequestOption) error {
	return c.callUpdateFieldDefinition(ctx, input, nil, nil, opts)
}

func (c *Client) callUpdateFieldDefinition(ctx context.Context, input *UpdateFieldDefinitionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UpdateFieldDefinition: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/field-definitions/%s", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}

// ArchiveFieldDefinition calls POST /v1/field-definitions/:id/archive (crm.field_definitions.archive).
//
// ArchiveFieldDefinition hides a definition from records and filters. Its key,
// identity and reserved unique values are kept. Requiredness is turned off,
// and restoring the definition does not turn it back on.
func (c *Client) ArchiveFieldDefinition(ctx context.Context, input *ArchiveFieldDefinitionInput, opts ...RequestOption) error {
	return c.callArchiveFieldDefinition(ctx, input, nil, nil, opts)
}

func (c *Client) callArchiveFieldDefinition(ctx context.Context, input *ArchiveFieldDefinitionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("ArchiveFieldDefinition: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/field-definitions/%s/archive", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// UnarchiveFieldDefinition calls POST /v1/field-definitions/:id/unarchive (crm.field_definitions.unarchive).
//
// UnarchiveFieldDefinition restores an archived definition with the same ID and
// key, within the 100 active definition limit.
func (c *Client) UnarchiveFieldDefinition(ctx context.Context, input *UnarchiveFieldDefinitionInput, opts ...RequestOption) error {
	return c.callUnarchiveFieldDefinition(ctx, input, nil, nil, opts)
}

func (c *Client) callUnarchiveFieldDefinition(ctx context.Context, input *UnarchiveFieldDefinitionInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UnarchiveFieldDefinition: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/field-definitions/%s/unarchive", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}
