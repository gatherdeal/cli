// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:cf2e43e19f083b0ce1bd88c9072cae77bdfdb669c87eeddf8946678b547103ad.
package crmv1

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

// ListLeads calls GET /v1/leads (crm.leads.list).
//
// ListLeads lists leads at the caller's permitted outlets, newest first or by
// need with sort=attention, with status, owner, contact resolution and phone.
// A linked contact's ID, name and phone are returned only to a caller who may
// read that contact. Use when finding leads to work.
func (c *Client) ListLeads(ctx context.Context, input *ListLeadsInput, opts ...RequestOption) (*ListLeadsOutput, error) {
	var out ListLeadsOutput
	if err := c.callListLeads(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListLeads(ctx context.Context, input *ListLeadsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/leads"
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
		if input.IsUnassigned {
			q.Set("is_unassigned", "true")
		}
		if input.Status != "" {
			q.Set("status", string(input.Status))
		}
		if input.InvalidReason != "" {
			q.Set("invalid_reason", string(input.InvalidReason))
		}
		if input.Resolution != "" {
			q.Set("resolution", string(input.Resolution))
		}
		if input.OwnerID != nil {
			q.Set("owner_id", *input.OwnerID)
		}
		if input.OutletID != nil {
			q.Set("outlet_id", *input.OutletID)
		}
		if input.ContactID != nil {
			q.Set("contact_id", *input.ContactID)
		}
		if input.SourceDefinitionID != nil {
			q.Set("source_definition_id", *input.SourceDefinitionID)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListLeadsAll walks forward through every page of ListLeads with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListLeadsAll(ctx context.Context, input *ListLeadsInput, opts ...RequestOption) iter.Seq2[Lead, error] {
	return func(yield func(Lead, error) bool) {
		var zero Lead
		var in ListLeadsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListLeadsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListLeads(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Leads
			if page == nil {
				yield(zero, errors.New("ListLeadsAll: response has no page"))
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
				yield(zero, errors.New("ListLeadsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListLeadsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// GetLead calls GET /v1/leads/:id (crm.leads.get).
//
// GetLead returns one lead: status, owner, source form, readable deal,
// and the submitted details while no contact is linked. A linked contact's ID,
// name and phone are returned only to a caller who may read that contact.
// Use when the lead ID is known.
func (c *Client) GetLead(ctx context.Context, input *GetLeadInput, opts ...RequestOption) (*GetLeadOutput, error) {
	var out GetLeadOutput
	if err := c.callGetLead(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetLead(ctx context.Context, input *GetLeadInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetLead: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/leads/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// UpdateLead calls PATCH /v1/leads/:id (crm.leads.update).
//
// UpdateLead changes a lead's status, invalid reason or owner. Status moves:
// new to contacted, qualified or invalid; contacted to qualified or invalid;
// qualified to invalid; invalid to new. Qualifying needs a linked contact,
// and a lead with a deal cannot be marked invalid. owner_id takes the user ID
// of a staff member at the lead outlet; null unassigns.
func (c *Client) UpdateLead(ctx context.Context, input *UpdateLeadInput, opts ...RequestOption) error {
	return c.callUpdateLead(ctx, input, nil, nil, opts)
}

func (c *Client) callUpdateLead(ctx context.Context, input *UpdateLeadInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UpdateLead: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/leads/%s", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}

// ClaimLead calls POST /v1/leads/:id/claim (crm.leads.claim).
//
// ClaimLead takes an unowned lead for the caller. Claiming a lead the caller
// already owns succeeds; a lead owned by someone else is refused.
func (c *Client) ClaimLead(ctx context.Context, input *ClaimLeadInput, opts ...RequestOption) error {
	return c.callClaimLead(ctx, input, nil, nil, opts)
}

func (c *Client) callClaimLead(ctx context.Context, input *ClaimLeadInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("ClaimLead: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/leads/%s/claim", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// ConvertLead calls POST /v1/leads/:id/convert (crm.leads.convert).
//
// Creates a deal for a lead and returns the deal ID. The lead must be qualified
// and have a person as its contact (needs crm.contact.read). pipeline_id and
// stage_id come from the sales pipelines list. A lead that already has a deal
// returns that deal's ID if the caller can read it, else CRM_LEAD_HAS_DEAL.
func (c *Client) ConvertLead(ctx context.Context, input *ConvertLeadInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callConvertLead(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callConvertLead(ctx context.Context, input *ConvertLeadInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("ConvertLead: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/leads/%s/convert", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// ResolveLeadContact calls POST /v1/leads/:id/resolve-contact (crm.leads.resolve_contact).
//
// Resolves or corrects a lead's contact and returns the lead ID. Supply exactly
// one of link, an existing contact at the lead outlet (needs crm.contact.read),
// and create, a new person there (needs crm.contact.write).
func (c *Client) ResolveLeadContact(ctx context.Context, input *ResolveLeadContactInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callResolveLeadContact(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callResolveLeadContact(ctx context.Context, input *ResolveLeadContactInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("ResolveLeadContact: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/leads/%s/resolve-contact", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
