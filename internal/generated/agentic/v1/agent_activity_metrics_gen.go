// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:57e5093ed725ca5b67b796aa6cb7bc2adf38d774e8290cf1fbdfeb666aeca2c8.
package agenticv1

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// GetAgentActivityMetrics calls GET /v1/agent-activity-metrics (agentic.agent_activity_metrics.get).
//
// GetAgentActivityMetrics counts visible live turns by local day and outcome.
// Optionally group by AI agent staff ID or outlet ID.
func (c *Client) GetAgentActivityMetrics(ctx context.Context, input *GetAgentActivityMetricsInput, opts ...RequestOption) (*GetAgentActivityMetricsOutput, error) {
	var out GetAgentActivityMetricsOutput
	if err := c.callGetAgentActivityMetrics(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetAgentActivityMetrics(ctx context.Context, input *GetAgentActivityMetricsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agent-activity-metrics"
	q := url.Values{}
	if input != nil {
		if input.From != "" {
			q.Set("from", input.From)
		}
		if input.To != "" {
			q.Set("to", input.To)
		}
		if input.TimeZone != nil {
			q.Set("time_zone", *input.TimeZone)
		}
		if len(input.StaffIDs) > 0 {
			q["staff_ids"] = input.StaffIDs
		}
		if len(input.OutletIDs) > 0 {
			q["outlet_ids"] = input.OutletIDs
		}
		if input.BindingID != "" {
			q.Set("binding_id", input.BindingID)
		}
		if input.GroupBy != nil {
			q.Set("group_by", *input.GroupBy)
		}
		if input.Top != nil {
			q.Set("top", strconv.FormatInt(int64(*input.Top), 10))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListAgentActivityMetricTurns calls GET /v1/agent-activity-metrics/turns (agentic.agent_activity_metrics.turns.list).
//
// ListAgentActivityMetricTurns lists the live turns behind a count from the
// AI agent activity report. Copy the report's date range, time zone, and
// filters. Select a daily count with date and an outcome count with outcome.
// For a grouped count, copy group_by and top. Use group_id for an ID, or set
// group_bucket to unassigned or other. Pass next_cursor as after with the same
// filters to see more turns. Use the execution and turn IDs to open a trace if
// you need more detail.
func (c *Client) ListAgentActivityMetricTurns(ctx context.Context, input *ListAgentActivityMetricTurnsInput, opts ...RequestOption) (*ListAgentActivityMetricTurnsOutput, error) {
	var out ListAgentActivityMetricTurnsOutput
	if err := c.callListAgentActivityMetricTurns(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callListAgentActivityMetricTurns(ctx context.Context, input *ListAgentActivityMetricTurnsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/agent-activity-metrics/turns"
	q := url.Values{}
	if input != nil {
		if input.From != "" {
			q.Set("from", input.From)
		}
		if input.To != "" {
			q.Set("to", input.To)
		}
		if input.TimeZone != nil {
			q.Set("time_zone", *input.TimeZone)
		}
		if len(input.StaffIDs) > 0 {
			q["staff_ids"] = input.StaffIDs
		}
		if len(input.OutletIDs) > 0 {
			q["outlet_ids"] = input.OutletIDs
		}
		if input.BindingID != "" {
			q.Set("binding_id", input.BindingID)
		}
		if input.GroupBy != nil {
			q.Set("group_by", *input.GroupBy)
		}
		if input.Top != nil {
			q.Set("top", strconv.FormatInt(int64(*input.Top), 10))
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
		if input.Date != "" {
			q.Set("date", input.Date)
		}
		if input.Outcome != "" {
			q.Set("outcome", string(input.Outcome))
		}
		if input.GroupID != nil {
			q.Set("group_id", *input.GroupID)
		}
		if input.GroupBucket != "" {
			q.Set("group_bucket", string(input.GroupBucket))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// ListAgentActivityMetricTurnsAll walks forward through every page of ListAgentActivityMetricTurns with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) ListAgentActivityMetricTurnsAll(ctx context.Context, input *ListAgentActivityMetricTurnsInput, opts ...RequestOption) iter.Seq2[AgentActivityMetricTurn, error] {
	return func(yield func(AgentActivityMetricTurn, error) bool) {
		var zero AgentActivityMetricTurn
		var in ListAgentActivityMetricTurnsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("ListAgentActivityMetricTurnsAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.ListAgentActivityMetricTurns(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Turns
			if page.Data == nil {
				yield(zero, errors.New("ListAgentActivityMetricTurnsAll: response has no page"))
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
				yield(zero, errors.New("ListAgentActivityMetricTurnsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("ListAgentActivityMetricTurnsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}
