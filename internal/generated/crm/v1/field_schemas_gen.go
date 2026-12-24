// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:4baf7e24599b45866f9aadb06d26d9245afef957f8794ca7d09906323d92035c.
package crmv1

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"net/url"
)

// GetFieldSchema calls GET /v1/field-schemas/:object_type (crm.field_schemas.get).
//
// GetFieldSchema reads an object type's field definitions and schema
// revision as one consistent snapshot. Sensitive definitions appear only with
// crm.sensitive_field.read at some outlet.
func (c *Client) GetFieldSchema(ctx context.Context, input *GetFieldSchemaInput, opts ...RequestOption) (*GetFieldSchemaOutput, error) {
	var out GetFieldSchemaOutput
	if err := c.callGetFieldSchema(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetFieldSchema(ctx context.Context, input *GetFieldSchemaInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetFieldSchema: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/field-schemas/%s", url.PathEscape(string(input.ObjectType)))
	q := url.Values{}
	{
		if input.WithArchived {
			q.Set("with_archived", "true")
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
