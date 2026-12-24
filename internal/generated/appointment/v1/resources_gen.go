// Code generated automatically. DO NOT EDIT.
// Contract: appointment v1, bundle digest sha256:7e9c7adf5e68a1e23db9340bfe4ae328cf2ef3e8869eaa7a3b22d8e41d829c15.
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

// ListResources calls GET /v1/resources (appointment.resources.list).
//
// ListResources lists staff (the people who perform services), rooms and
// equipment.
func (c *Client) ListResources(ctx context.Context, input *FetchResourcesLocalizedInput, opts ...RequestOption) (*ListResourcesOutput, error) {
	var out ListResourcesOutput
	if err := c.callListResources(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListResources(ctx context.Context, input *FetchResourcesLocalizedInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/resources"
	q := url.Values{}
	if input != nil {
		if input.Search != "" {
			q.Set("search", input.Search)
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
		if input.Kind != nil {
			q.Set("kind", string(*input.Kind))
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

// ListResourcesAll walks forward through every page of ListResources with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListResourcesAll(ctx context.Context, input *FetchResourcesLocalizedInput, opts ...RequestOption) iter.Seq2[ResourceListItem, error] {
	return func(yield func(ResourceListItem, error) bool) {
		var zero ResourceListItem
		var in FetchResourcesLocalizedInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListResourcesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListResources(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Resources
			if page.Data == nil {
				yield(zero, errors.New("ListResourcesAll: response has no page"))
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
				yield(zero, errors.New("ListResourcesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListResourcesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// GetResource calls GET /v1/resources/:id (appointment.resources.get).
//
// GetResource returns one staff member, room or equipment item.
func (c *Client) GetResource(ctx context.Context, input *FetchResourcesByIDLocalizedInput, opts ...RequestOption) (*GetResourceOutput, error) {
	var out GetResourceOutput
	if err := c.callGetResource(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetResource(ctx context.Context, input *FetchResourcesByIDLocalizedInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetResource: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/resources/%s", url.PathEscape(input.ID))
	q := url.Values{}
	{
		if input.Language != "" {
			q.Set("language", string(input.Language))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}
