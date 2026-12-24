// Code generated automatically. DO NOT EDIT.
// Contract: whatsapp v1, bundle digest sha256:3e55896ddeb104ad767a8a5402bb86fd09cf599e2638c543c4da5a9aed6a3633.
package whatsappv1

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

// FetchMessageTemplates calls GET /v1/message-templates (whatsapp.message_templates.list).
//
// FetchMessageTemplates lists message templates visible to the caller,
// optionally filtered by name prefix. Use when finding a reusable template by
// name.
func (c *Client) FetchMessageTemplates(ctx context.Context, input *FetchMessageTemplatesInput, opts ...RequestOption) (*FetchMessageTemplatesOutput, error) {
	var out FetchMessageTemplatesOutput
	if err := c.callFetchMessageTemplates(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchMessageTemplates(ctx context.Context, input *FetchMessageTemplatesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/message-templates"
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
		if input.Name != "" {
			q.Set("name", input.Name)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchMessageTemplatesAll walks forward through every page of FetchMessageTemplates with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchMessageTemplatesAll(ctx context.Context, input *FetchMessageTemplatesInput, opts ...RequestOption) iter.Seq2[MessageTemplate, error] {
	return func(yield func(MessageTemplate, error) bool) {
		var zero MessageTemplate
		var in FetchMessageTemplatesInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchMessageTemplatesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchMessageTemplates(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Templates
			if page.Data == nil {
				yield(zero, errors.New("FetchMessageTemplatesAll: response has no page"))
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
				yield(zero, errors.New("FetchMessageTemplatesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchMessageTemplatesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateMessageTemplate calls POST /v1/message-templates (whatsapp.message_templates.create).
//
// Creates a reusable message template with parameter definitions and text
// variants. Use when saving wording and placeholders for future WhatsApp
// messages.
func (c *Client) CreateMessageTemplate(ctx context.Context, input *CreateMessageTemplateInput, opts ...RequestOption) (*MessageTemplateOutput, error) {
	var out MessageTemplateOutput
	if err := c.callCreateMessageTemplate(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateMessageTemplate(ctx context.Context, input *CreateMessageTemplateInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/message-templates"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// DeleteMessageTemplate calls DELETE /v1/message-templates/:template_id (whatsapp.message_templates.delete).
//
// DeleteMessageTemplate deletes a saved message template by ID. Use when
// removing a template that is no longer needed.
func (c *Client) DeleteMessageTemplate(ctx context.Context, input *DeleteMessageTemplateInput, opts ...RequestOption) error {
	return c.callDeleteMessageTemplate(ctx, input, nil, nil, opts)
}

func (c *Client) callDeleteMessageTemplate(ctx context.Context, input *DeleteMessageTemplateInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("DeleteMessageTemplate: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/message-templates/%s", url.PathEscape(input.TemplateID))
	return c.do(ctx, http.MethodDelete, path, nil, nil, out, raw, opts)
}

// FetchMessageTemplate calls GET /v1/message-templates/:template_id (whatsapp.message_templates.get).
//
// FetchMessageTemplate retrieves a message template by ID with its parameter
// definitions and text variants. Use when checking the inputs or wording of a
// known template.
func (c *Client) FetchMessageTemplate(ctx context.Context, input *FetchMessageTemplateInput, opts ...RequestOption) (*MessageTemplateOutput, error) {
	var out MessageTemplateOutput
	if err := c.callFetchMessageTemplate(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchMessageTemplate(ctx context.Context, input *FetchMessageTemplateInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchMessageTemplate: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/message-templates/%s", url.PathEscape(input.TemplateID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// ReplaceMessageTemplate calls PUT /v1/message-templates/:template_id (whatsapp.message_templates.replace).
//
// ReplaceMessageTemplate replaces a message template's settings, parameter
// definitions, and complete set of text variants. Use when revising a saved
// template, including removing variants omitted from the replacement.
func (c *Client) ReplaceMessageTemplate(ctx context.Context, input *ReplaceMessageTemplateInput, opts ...RequestOption) (*MessageTemplateOutput, error) {
	var out MessageTemplateOutput
	if err := c.callReplaceMessageTemplate(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callReplaceMessageTemplate(ctx context.Context, input *ReplaceMessageTemplateInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("ReplaceMessageTemplate: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/message-templates/%s", url.PathEscape(input.TemplateID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPut, path, nil, body, out, raw, opts)
}

// PreviewMessageTemplate calls POST /v1/message-templates/:template_id/preview (whatsapp.message_templates.preview).
//
// PreviewMessageTemplate renders every variant of a saved message template with
// the supplied parameter values and flags text that exceeds the message length
// limit. Use when checking the rendered wording and length before sending.
func (c *Client) PreviewMessageTemplate(ctx context.Context, input *PreviewMessageTemplateInput, opts ...RequestOption) (*PreviewMessageTemplateOutput, error) {
	var out PreviewMessageTemplateOutput
	if err := c.callPreviewMessageTemplate(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callPreviewMessageTemplate(ctx context.Context, input *PreviewMessageTemplateInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PreviewMessageTemplate: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/message-templates/%s/preview", url.PathEscape(input.TemplateID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
