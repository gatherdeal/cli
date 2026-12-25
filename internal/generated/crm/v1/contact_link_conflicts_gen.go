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

// ListContactLinkConflicts calls GET /v1/contact-link-conflicts (crm.contact_link_conflicts.list).
//
// ListContactLinkConflicts lists customer accounts without a contact that wait
// for staff to decide about them.
func (c *Client) ListContactLinkConflicts(ctx context.Context, input *ListContactLinkConflictsInput, opts ...RequestOption) (*ListContactLinkConflictsOutput, error) {
	var out ListContactLinkConflictsOutput
	if err := c.callListContactLinkConflicts(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListContactLinkConflicts(ctx context.Context, input *ListContactLinkConflictsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/contact-link-conflicts"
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

// ListContactLinkConflictsAll walks forward through every page of ListContactLinkConflicts with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListContactLinkConflictsAll(ctx context.Context, input *ListContactLinkConflictsInput, opts ...RequestOption) iter.Seq2[ContactLinkConflict, error] {
	return func(yield func(ContactLinkConflict, error) bool) {
		var zero ContactLinkConflict
		var in ListContactLinkConflictsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListContactLinkConflictsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListContactLinkConflicts(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.ContactLinkConflicts
			if page.Data == nil {
				yield(zero, errors.New("ListContactLinkConflictsAll: response has no page"))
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
				yield(zero, errors.New("ListContactLinkConflictsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListContactLinkConflictsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// ResolveContactLinkConflict calls POST /v1/contact-link-conflicts/:id/resolve (crm.contact_link_conflicts.resolve).
//
// Resolves an open link conflict, given the contact and link revision the list
// showed. same_person gives the account the contact and its history; on an
// unlinked conflict target_contact_id names another contact without an account.
// The account's phone goes to that contact too. Another account that had the
// contact gets an unlinked conflict. different_person takes the phone off the
// contact and links the account as a sign-up does; the conflict stays open when
// another contact that holds the phone needs the same decision. A contact of an
// account that still has the number keeps it: the resolved account then gets a
// contact without it, and is_phone_kept is true.
func (c *Client) ResolveContactLinkConflict(ctx context.Context, input *ResolveContactLinkConflictInput, opts ...RequestOption) (*ResolveContactLinkConflictOutput, error) {
	var out ResolveContactLinkConflictOutput
	if err := c.callResolveContactLinkConflict(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callResolveContactLinkConflict(ctx context.Context, input *ResolveContactLinkConflictInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("ResolveContactLinkConflict: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/contact-link-conflicts/%s/resolve", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}
