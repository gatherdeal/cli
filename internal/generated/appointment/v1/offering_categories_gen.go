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

// ListOfferingCategories calls GET /v1/offering-categories (appointment.offering_categories.list).
//
// ListOfferingCategories lists the categories that group services.
func (c *Client) ListOfferingCategories(ctx context.Context, input *FetchOfferingCategoriesLocalizedInput, opts ...RequestOption) (*ListOfferingCategoriesOutput, error) {
	var out ListOfferingCategoriesOutput
	if err := c.callListOfferingCategories(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListOfferingCategories(ctx context.Context, input *FetchOfferingCategoriesLocalizedInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/offering-categories"
	q := url.Values{}
	if input != nil {
		if input.IsActive != nil {
			q.Set("is_active", strconv.FormatBool(*input.IsActive))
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
		if input.SearchTerm != "" {
			q.Set("q", input.SearchTerm)
		}
		if input.SortBy != "" {
			q.Set("sort", input.SortBy)
		}
		if input.Language != "" {
			q.Set("language", string(input.Language))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListOfferingCategoriesAll walks forward through every page of ListOfferingCategories with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListOfferingCategoriesAll(ctx context.Context, input *FetchOfferingCategoriesLocalizedInput, opts ...RequestOption) iter.Seq2[OfferingCategory, error] {
	return func(yield func(OfferingCategory, error) bool) {
		var zero OfferingCategory
		var in FetchOfferingCategoriesLocalizedInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListOfferingCategoriesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListOfferingCategories(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.OfferingCategories
			if page.Data == nil {
				yield(zero, errors.New("ListOfferingCategoriesAll: response has no page"))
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
				yield(zero, errors.New("ListOfferingCategoriesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListOfferingCategoriesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// GetOfferingCategory calls GET /v1/offering-categories/:id (appointment.offering_categories.get).
//
// GetOfferingCategory returns one category of services.
func (c *Client) GetOfferingCategory(ctx context.Context, input *FetchOfferingCategoriesByIDLocalizedInput, opts ...RequestOption) (*GetOfferingCategoryOutput, error) {
	var out GetOfferingCategoryOutput
	if err := c.callGetOfferingCategory(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetOfferingCategory(ctx context.Context, input *FetchOfferingCategoriesByIDLocalizedInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetOfferingCategory: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/offering-categories/%s", url.PathEscape(input.ID))
	q := url.Values{}
	{
		if input.Language != "" {
			q.Set("language", string(input.Language))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
