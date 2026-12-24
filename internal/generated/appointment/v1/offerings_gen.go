// Code generated automatically. DO NOT EDIT.
// Contract: appointment v1, bundle digest sha256:1baa65d1a7f0b7c2e72330827a89616174860756eef074f05436dd94b2edbdba.
package appointmentv1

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

// ListOfferings calls GET /v1/offerings (appointment.offerings.list).
//
// ListOfferings lists the services that can be booked, with their duration,
// price and what each appointment needs. price is the service's own price:
// a staff member, room or equipment chosen for a requirement may have a
// different one, listed under requirements.members when getting one service.
// display_price is the lowest amount a customer may pay for a single
// appointment. The binding price is fixed when the booking is made.
func (c *Client) ListOfferings(ctx context.Context, input *FetchOfferingsLocalizedInput, opts ...RequestOption) (*ListOfferingsOutput, error) {
	var out ListOfferingsOutput
	if err := c.callListOfferings(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListOfferings(ctx context.Context, input *FetchOfferingsLocalizedInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/offerings"
	q := url.Values{}
	if input != nil {
		if input.SearchTerm != "" {
			q.Set("q", input.SearchTerm)
		}
		if input.SortBy != "" {
			q.Set("sort", input.SortBy)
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
		if input.Mode != nil {
			q.Set("mode", string(*input.Mode))
		}
		if input.CategoryID != "" {
			q.Set("category_id", input.CategoryID)
		}
		if input.EligibleResourceID != "" {
			q.Set("eligible_resource_id", input.EligibleResourceID)
		}
		if input.IsActive != nil {
			q.Set("is_active", strconv.FormatBool(*input.IsActive))
		}
		if input.Language != "" {
			q.Set("language", string(input.Language))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListOfferingsAll walks forward through every page of ListOfferings with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListOfferingsAll(ctx context.Context, input *FetchOfferingsLocalizedInput, opts ...RequestOption) iter.Seq2[Offering, error] {
	return func(yield func(Offering, error) bool) {
		var zero Offering
		var in FetchOfferingsLocalizedInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListOfferingsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListOfferings(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Offerings
			if page.Data == nil {
				yield(zero, errors.New("ListOfferingsAll: response has no page"))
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
				yield(zero, errors.New("ListOfferingsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListOfferingsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// GetOffering calls GET /v1/offerings/:id (appointment.offerings.get).
//
// GetOffering returns one service with its requirements, the staff, rooms or
// equipment that can fill them, its parts and its seat types. Use it to learn
// what to send to availability. price is the service's own price: a staff
// member, room or equipment chosen for a requirement may have a different one,
// in requirements.members.price. display_price is the lowest amount a customer
// may pay for a single appointment. The binding price is fixed when the booking
// is made.
func (c *Client) GetOffering(ctx context.Context, input *FetchOfferingsByIDLocalizedInput, opts ...RequestOption) (*GetOfferingOutput, error) {
	var out GetOfferingOutput
	if err := c.callGetOffering(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetOffering(ctx context.Context, input *FetchOfferingsByIDLocalizedInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetOffering: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/offerings/%s", url.PathEscape(input.ID))
	q := url.Values{}
	{
		if input.Language != "" {
			q.Set("language", string(input.Language))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
