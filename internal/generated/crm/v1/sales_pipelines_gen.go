// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:72cba12e07da418fa989b9c44511659803becadc95bcbbad450198a51ea624c9.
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
)

// ListPipelines calls GET /v1/sales-pipelines (crm.sales_pipelines.list).
//
// ListPipelines lists the organization's sales pipelines, optionally with their
// stages in order. Use when finding a pipeline or the stage IDs needed for a
// deal.
func (c *Client) ListPipelines(ctx context.Context, input *ListPipelinesInput, opts ...RequestOption) (*ListPipelinesOutput, error) {
	var out ListPipelinesOutput
	if err := c.callListPipelines(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListPipelines(ctx context.Context, input *ListPipelinesInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/sales-pipelines"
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
		if input.Filter != nil {
			filterJSON, err := json.Marshal(input.Filter)
			if err != nil {
				return fmt.Errorf("encode query parameter %q: %w", "filter", err)
			}
			q.Set("filter", base64.RawURLEncoding.EncodeToString(filterJSON))
		}
		if input.Query != "" {
			q.Set("q", input.Query)
		}
		if input.WithStages {
			q.Set("with_stages", "true")
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListPipelinesAll walks forward through every page of ListPipelines with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListPipelinesAll(ctx context.Context, input *ListPipelinesInput, opts ...RequestOption) iter.Seq2[PipelineBrief, error] {
	return func(yield func(PipelineBrief, error) bool) {
		var zero PipelineBrief
		var in ListPipelinesInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListPipelinesAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListPipelines(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.SalesPipelines
			if page.Data == nil {
				yield(zero, errors.New("ListPipelinesAll: response has no page"))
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
				yield(zero, errors.New("ListPipelinesAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListPipelinesAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}
