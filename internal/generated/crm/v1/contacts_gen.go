// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:069dfaca5f98e586ac3d7c9c5938d708010783796f01dc1d766f7dd1cd61189d.
package crmv1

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

// FetchContacts calls GET /v1/contacts (crm.contacts.list).
//
// FetchContacts lists CRM contacts visible to the caller, with filters.
// Use when browsing contacts or finding contacts that match given criteria.
func (c *Client) FetchContacts(ctx context.Context, input *FetchContactsInput, opts ...RequestOption) (*FetchContactsOutput, error) {
	var out FetchContactsOutput
	if err := c.callFetchContacts(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchContacts(ctx context.Context, input *FetchContactsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/contacts"
	q := url.Values{}
	if input != nil {
		if len(input.IDs) > 0 {
			q["id"] = input.IDs
		}
		if len(input.ExcludeIDs) > 0 {
			q["exclude_id"] = input.ExcludeIDs
		}
		if input.Kind != "" {
			q.Set("kind", string(input.Kind))
		}
		if input.IsVerified != nil {
			q.Set("is_verified", strconv.FormatBool(*input.IsVerified))
		}
		if input.Name != nil {
			q.Set("name", *input.Name)
		}
		if input.Phone != nil {
			q.Set("phone", *input.Phone)
		}
		if input.PhoneExact != nil {
			q.Set("phone_exact", *input.PhoneExact)
		}
		if input.HasPhone != nil {
			q.Set("has_phone", strconv.FormatBool(*input.HasPhone))
		}
		if input.Email != nil {
			q.Set("email", *input.Email)
		}
		if len(input.TagIDs) > 0 {
			q["tag_id"] = input.TagIDs
		}
		if input.TagIDsConjunction != nil {
			q.Set("tag_id_conjunction", string(*input.TagIDsConjunction))
		}
		if input.SearchTerm != "" {
			q.Set("q", input.SearchTerm)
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
		if !input.StartTime.IsZero() {
			q.Set("start_at", input.StartTime.Format(time.RFC3339Nano))
		}
		if !input.EndTime.IsZero() {
			q.Set("end_at", input.EndTime.Format(time.RFC3339Nano))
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
		if input.WithPhones {
			q.Set("with_phones", "true")
		}
		if input.WithEmails {
			q.Set("with_emails", "true")
		}
		if input.WithTags {
			q.Set("with_tags", "true")
		}
		if input.WithAttributes {
			q.Set("with_attributes", "true")
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchContactsAll walks forward through every page of FetchContacts with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchContactsAll(ctx context.Context, input *FetchContactsInput, opts ...RequestOption) iter.Seq2[ContactView, error] {
	return func(yield func(ContactView, error) bool) {
		var zero ContactView
		var in FetchContactsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchContactsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchContacts(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Contacts
			if page.Data == nil {
				yield(zero, errors.New("FetchContactsAll: response has no page"))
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
				yield(zero, errors.New("FetchContactsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchContactsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateContact calls POST /v1/contacts (crm.contacts.create).
//
// Creates one CRM contact and returns its ID. Use when adding a single person
// or business.
func (c *Client) CreateContact(ctx context.Context, input *CreateContactInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateContact(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateContact(ctx context.Context, input *CreateContactInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contacts"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// FetchContactByID calls GET /v1/contacts/:id (crm.contacts.get).
//
// FetchContactByID retrieves one contact by ID. Use when the contact ID is
// known and its details are needed.
func (c *Client) FetchContactByID(ctx context.Context, input *FetchContactByIDInput, opts ...RequestOption) (*FetchContactByIDOutput, error) {
	var out FetchContactByIDOutput
	if err := c.callFetchContactByID(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchContactByID(ctx context.Context, input *FetchContactByIDInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchContactByID: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contacts/%s", url.PathEscape(input.ID))
	q := url.Values{}
	{
		if input.WithPhones {
			q.Set("with_phones", "true")
		}
		if input.WithEmails {
			q.Set("with_emails", "true")
		}
		if input.WithTags {
			q.Set("with_tags", "true")
		}
		if input.WithAttributes {
			q.Set("with_attributes", "true")
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// PartialUpdateContactByID calls PATCH /v1/contacts/:id (crm.contacts.update).
//
// PartialUpdateContactByID updates the supplied fields of an existing contact.
// Use when correcting or changing details of a known contact.
func (c *Client) PartialUpdateContactByID(ctx context.Context, input *PartialUpdateContactByIDInput, opts ...RequestOption) error {
	return c.callPartialUpdateContactByID(ctx, input, nil, nil, opts)
}

func (c *Client) callPartialUpdateContactByID(ctx context.Context, input *PartialUpdateContactByIDInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("PartialUpdateContactByID: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contacts/%s", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}

// UnlinkContactAccount calls POST /v1/contacts/:id/unlink-account (crm.contacts.unlink_account).
//
// Takes the customer account off a contact, keeps the link history and opens a
// link conflict for the account. The contact is never given to another account
// automatically.
func (c *Client) UnlinkContactAccount(ctx context.Context, input *UnlinkContactAccountInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callUnlinkContactAccount(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callUnlinkContactAccount(ctx context.Context, input *UnlinkContactAccountInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("UnlinkContactAccount: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contacts/%s/unlink-account", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// BatchCreateContacts calls POST /v1/contacts/batch-create (crm.contacts.batch_create).
//
// Creates up to 100 contacts in one outlet in a single atomic batch. Use when
// several contacts must be added together.
func (c *Client) BatchCreateContacts(ctx context.Context, input *BatchInputBatchCreateContactItem, opts ...RequestOption) (*BatchOutputKeyedAcknowledgment, error) {
	var out BatchOutputKeyedAcknowledgment
	if err := c.callBatchCreateContacts(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callBatchCreateContacts(ctx context.Context, input *BatchInputBatchCreateContactItem, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contacts/batch-create"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// ResolveOutletContact calls POST /v1/outlets/:outlet_id/resolve-contact (crm.contacts.find_or_create).
//
// Finds a CRM contact at the authorized outlet by phone, or creates a person if
// the phone is unclaimed. Send match.type=phone and the number in match.phone.
// An existing contact is never modified. A phone held outside the outlet
// returns a conflict. When the conflict includes a share hint, share the
// contact to the outlet and retry.
func (c *Client) ResolveOutletContact(ctx context.Context, input *ResolveOutletContactInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callResolveOutletContact(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callResolveOutletContact(ctx context.Context, input *ResolveOutletContactInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("ResolveOutletContact: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/outlets/%s/resolve-contact", url.PathEscape(input.OutletID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// ShareOutletContact calls POST /v1/outlets/:outlet_id/share-contact (crm.contact_outlet_shares.grant_access).
//
// Shares an existing CRM contact by phone with an authorized outlet and records
// the reason in contact history. Use for walk-ins or when a customer requests
// sharing. The home outlet is preserved.
func (c *Client) ShareOutletContact(ctx context.Context, input *ShareOutletContactInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callShareOutletContact(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callShareOutletContact(ctx context.Context, input *ShareOutletContactInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("ShareOutletContact: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/outlets/%s/share-contact", url.PathEscape(input.OutletID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
