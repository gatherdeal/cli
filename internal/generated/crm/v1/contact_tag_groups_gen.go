// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:2c565ec17645bbfcabc4fd053077609f073dc6174c3abfb24f99d2e0da28c01b.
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

// FetchContactTagGroups calls GET /v1/contact-tag-groups (crm.contact_tag_groups.list).
//
// FetchContactTagGroups lists the organization's groups, including archived
// groups.
func (c *Client) FetchContactTagGroups(ctx context.Context, input *FetchContactTagGroupsInput, opts ...RequestOption) (*FetchContactTagGroupsOutput, error) {
	var out FetchContactTagGroupsOutput
	if err := c.callFetchContactTagGroups(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchContactTagGroups(ctx context.Context, input *FetchContactTagGroupsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/contact-tag-groups"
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
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchContactTagGroupsAll walks forward through every page of FetchContactTagGroups with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchContactTagGroupsAll(ctx context.Context, input *FetchContactTagGroupsInput, opts ...RequestOption) iter.Seq2[ContactTagGroup, error] {
	return func(yield func(ContactTagGroup, error) bool) {
		var zero ContactTagGroup
		var in FetchContactTagGroupsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchContactTagGroupsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchContactTagGroups(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Groups
			if page == nil {
				yield(zero, errors.New("FetchContactTagGroupsAll: response has no page"))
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
				yield(zero, errors.New("FetchContactTagGroupsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchContactTagGroupsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateContactTagGroup calls POST /v1/contact-tag-groups (crm.contact_tag_groups.create).
//
// Creates a contact tag group and returns its ID. Use single selection for
// mutually exclusive tags.
func (c *Client) CreateContactTagGroup(ctx context.Context, input *CreateContactTagGroupInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateContactTagGroup(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateContactTagGroup(ctx context.Context, input *CreateContactTagGroupInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/contact-tag-groups"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// ArchiveContactTagGroup calls DELETE /v1/contact-tag-groups/:id (crm.contact_tag_groups.delete).
//
// ArchiveContactTagGroup archives a group and retains its tags and existing
// assignments.
func (c *Client) ArchiveContactTagGroup(ctx context.Context, input *ArchiveContactTagGroupInput, opts ...RequestOption) error {
	return c.callArchiveContactTagGroup(ctx, input, nil, nil, opts)
}

func (c *Client) callArchiveContactTagGroup(ctx context.Context, input *ArchiveContactTagGroupInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("ArchiveContactTagGroup: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contact-tag-groups/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodDelete, path, nil, nil, out, raw, opts)
}

// GetContactTagGroup calls GET /v1/contact-tag-groups/:id (crm.contact_tag_groups.get).
//
// GetContactTagGroup retrieves one group and its selection mode.
func (c *Client) GetContactTagGroup(ctx context.Context, input *GetContactTagGroupInput, opts ...RequestOption) (*GetContactTagGroupOutput, error) {
	var out GetContactTagGroupOutput
	if err := c.callGetContactTagGroup(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetContactTagGroup(ctx context.Context, input *GetContactTagGroupInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetContactTagGroup: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contact-tag-groups/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// UpdateContactTagGroup calls PATCH /v1/contact-tag-groups/:id (crm.contact_tag_groups.update).
//
// UpdateContactTagGroup changes the supplied fields. A switch to single
// selection requires every contact to satisfy the new limit.
func (c *Client) UpdateContactTagGroup(ctx context.Context, input *UpdateContactTagGroupInput, opts ...RequestOption) error {
	return c.callUpdateContactTagGroup(ctx, input, nil, nil, opts)
}

func (c *Client) callUpdateContactTagGroup(ctx context.Context, input *UpdateContactTagGroupInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("UpdateContactTagGroup: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contact-tag-groups/%s", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}
