// Code generated automatically. DO NOT EDIT.
// Contract: identity v1, bundle digest sha256:d1ddbd515059295b1d0e1b3654cbd96aefcc564526a155d948d864c49b7289ef.
package identityv1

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

// FetchOutlets calls GET /v1/outlets (identity.outlets.list).
//
// Lists the outlets the caller may access within the authorized organization.
// Use when finding an outlet or its ID.
func (c *Client) FetchOutlets(ctx context.Context, input *FetchOutletsInput, opts ...RequestOption) (*FetchOutletsOutput, error) {
	var out FetchOutletsOutput
	if err := c.callFetchOutlets(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchOutlets(ctx context.Context, input *FetchOutletsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/outlets"
	q := url.Values{}
	if input != nil {
		if input.OrganizationID != "" {
			q.Set("organization_id", input.OrganizationID)
		}
		if len(input.IDs) > 0 {
			q["id"] = input.IDs
		}
		if input.Name != "" {
			q.Set("name", input.Name)
		}
		if len(input.Codes) > 0 {
			q["code"] = input.Codes
		}
		if input.IsMaster != nil {
			q.Set("is_master", strconv.FormatBool(*input.IsMaster))
		}
		if input.WithOwner {
			q.Set("with_owner", "true")
		}
		if input.WithOrganization {
			q.Set("with_organization", "true")
		}
		if input.SearchTerm != "" {
			q.Set("q", input.SearchTerm)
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

// FetchOutletsAll walks forward through every page of FetchOutlets with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchOutletsAll(ctx context.Context, input *FetchOutletsInput, opts ...RequestOption) iter.Seq2[Outlet, error] {
	return func(yield func(Outlet, error) bool) {
		var zero Outlet
		var in FetchOutletsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchOutletsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchOutlets(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Outlets
			if page == nil {
				yield(zero, errors.New("FetchOutletsAll: response has no page"))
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
				yield(zero, errors.New("FetchOutletsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchOutletsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// FetchOutletByID calls GET /v1/outlets/:id (identity.outlets.get).
//
// Retrieves one outlet by ID. Use when the outlet ID is known and its details
// are needed.
func (c *Client) FetchOutletByID(ctx context.Context, input *FetchOutletByIDInput, opts ...RequestOption) (*FetchOutletByIDOutput, error) {
	var out FetchOutletByIDOutput
	if err := c.callFetchOutletByID(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchOutletByID(ctx context.Context, input *FetchOutletByIDInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchOutletByID: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/outlets/%s", url.PathEscape(input.IDOrCode))
	q := url.Values{}
	{
		if input.WithOwner {
			q.Set("with_owner", "true")
		}
		if input.WithOrganization {
			q.Set("with_organization", "true")
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchOutletOpeningDays calls GET /v1/outlets/:id/opening-days (identity.outlets.opening_days.get).
//
// FetchOutletOpeningDays returns the hours that apply to the outlet on each
// local date from from to to, both included, at most 62 dates. Precedence
// is already applied: the outlet's special day covering a date, else the
// organization's, else the outlet's own week, else the organization's week. A
// closed day has empty intervals and a level; special_day, when present, is the
// reason, with its name and the public holiday it answers. Without special_day
// the normal week closes it. A public holiday nobody decided is open as normal.
// No level means no hours are stated, which differs from closed.
func (c *Client) FetchOutletOpeningDays(ctx context.Context, input *FetchOutletOpeningDaysInput, opts ...RequestOption) (*FetchOpeningDaysOutput, error) {
	var out FetchOpeningDaysOutput
	if err := c.callFetchOutletOpeningDays(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchOutletOpeningDays(ctx context.Context, input *FetchOutletOpeningDaysInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchOutletOpeningDays: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/outlets/%s/opening-days", url.PathEscape(input.OutletID))
	q := url.Values{}
	{
		if input.From != "" {
			q.Set("from", input.From)
		}
		if input.To != "" {
			q.Set("to", input.To)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
